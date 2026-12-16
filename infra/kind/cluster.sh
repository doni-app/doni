# Funções do cluster local, usadas pelas tasks em mise-tasks/dev.
# O cluster se chama "doni" (contexto kind-doni); o registro de imagens,
# "doni-registry" (localhost:5001), fica fora dele e sobrevive ao --reset.

CLUSTER=doni
CONTEXT=kind-doni
NODE=doni-control-plane
REGISTRY=doni-registry
REGISTRY_PORT=5001
REGISTRY_IMAGE=registry:3.1.3

say() { printf '\033[1;34m▶\033[0m %s\n' "$*"; }

require_docker() {
	if ! docker info >/dev/null 2>&1; then
		echo "O Docker não está rodando. Ligue o Docker e tente de novo." >&2
		exit 1
	fi
}

cluster_exists() { kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; }

ensure_registry() {
	if [ "$(docker inspect -f '{{.State.Running}}' "$REGISTRY" 2>/dev/null || true)" != true ]; then
		if docker inspect "$REGISTRY" >/dev/null 2>&1; then
			say "Ligando o registro de imagens ($REGISTRY)"
			docker start "$REGISTRY" >/dev/null
		else
			say "Criando o registro de imagens ($REGISTRY, localhost:$REGISTRY_PORT)"
			docker run -d --restart=always -p "127.0.0.1:$REGISTRY_PORT:5000" \
				--name "$REGISTRY" "$REGISTRY_IMAGE" >/dev/null
		fi
	fi
}

ensure_cluster() {
	if ! cluster_exists; then
		say "Criando o cluster kind ($CLUSTER)"
		kind create cluster --config "$MISE_PROJECT_ROOT/infra/kind/cluster.yaml"
	elif [ "$(docker inspect -f '{{.State.Running}}' "$NODE")" != true ]; then
		say "Ligando o cluster ($CLUSTER)"
		docker start "$NODE" >/dev/null
	fi
	# Logo depois de ligar, a API responde antes de aceitar pedidos (até
	# "Forbidden"). Tenta de novo por até 3 minutos.
	local i
	for i in $(seq 1 90); do
		if kubectl --context "$CONTEXT" wait --for=condition=Ready node --all --timeout=2s >/dev/null 2>&1; then
			return 0
		fi
		sleep 2
	done
	echo "O cluster $CLUSTER não ficou pronto em 3 minutos. Tente: mise run dev --reset" >&2
	exit 1
}

# O nó do kind não enxerga o localhost do computador. O containerd do nó
# passa a buscar localhost:5001 no container do registro, pela rede "kind".
# https://kind.sigs.k8s.io/docs/user/local-registry/
connect_registry() {
	local dir="/etc/containerd/certs.d/localhost:$REGISTRY_PORT"
	docker exec "$NODE" mkdir -p "$dir"
	printf '[host."http://%s:5000"]\n' "$REGISTRY" | docker exec -i "$NODE" cp /dev/stdin "$dir/hosts.toml"
	if [ "$(docker inspect -f '{{json .NetworkSettings.Networks.kind}}' "$REGISTRY")" = null ]; then
		docker network connect kind "$REGISTRY"
	fi
	# Avisa o Tilt (e quem mais ler) onde fica o registro.
	kubectl --context "$CONTEXT" apply -f - >/dev/null <<YAML
apiVersion: v1
kind: ConfigMap
metadata:
  name: local-registry-hosting
  namespace: kube-public
data:
  localRegistryHosting.v1: |
    host: "localhost:$REGISTRY_PORT"
    help: "https://kind.sigs.k8s.io/docs/user/local-registry/"
YAML
}
