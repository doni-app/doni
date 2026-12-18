# Ambiente local do Doni (ADR 0027, 0084). Suba com `mise run dev`, que cria
# o cluster e o registro antes de chamar o Tilt.
#
# Este arquivo só escolhe o que ligar. Cada peça de infraestrutura tem o seu
# Tiltfile em infra/<peça>/, e os serviços usam o chart de infra/charts/service.

# Extensões do Tilt fixadas num commit, para não mudarem sozinhas.
v1alpha1.extension_repo(
    name='default',
    url='https://github.com/tilt-dev/tilt-extensions',
    ref='e72f135bc8aed2bb3d63f227f5508e6deb4560a9',
)

# Trava: nunca aplicar nada fora do cluster local.
if k8s_context() != 'kind-doni':
    fail('O ambiente local só roda no contexto kind-doni (agora: %s). Use `mise run dev`.' % k8s_context())

# As senhas do ambiente local não são segredo (só valem dentro do kind), e
# esconder nomes de usuário como "identity" deixaria os logs ilegíveis.
secret_settings(disable_scrub=True)

# A instalação do Zitadel roda os Jobs de preparo do banco e passa dos 30 s
# padrão do Tilt.
update_settings(k8s_upsert_timeout_secs=600)

config.define_string('profile')
config.define_string('only')
config.define_bool('seed')
cfg = config.parse()

PROFILE = cfg.get('profile', 'base')
ONLY = [s.strip() for s in cfg.get('only', '').split(',') if s.strip()]

# Perfis (ADR 0084). A infraestrutura entra em todos; a lista diz os serviços.
# O notification está na base para o caminho dos eventos rodar sempre inteiro.
BASE = ['identity', 'organization', 'notification']
PROFILES = {
    'infra': [],
    'base': BASE,
    'doacao': BASE + ['inventory', 'donation', 'payment'],
    'tudo': BASE + [
        'beneficiary', 'campaign', 'donation', 'inventory', 'payment',
        'reputation', 'search', 'volunteer',
    ],
}
if PROFILE not in PROFILES:
    fail('Perfil desconhecido: %s. Use um destes: %s' % (PROFILE, ', '.join(PROFILES.keys())))

services = ONLY if ONLY else PROFILES[PROFILE]
print('Perfil: %s · serviços: %s' % (PROFILE, ', '.join(services) or 'nenhum'))

# Infraestrutura (perfil infra, em todos os perfis).
k8s_yaml('infra/namespaces/namespaces.yaml')
k8s_resource(
    new_name='namespaces',
    objects=['doni:namespace', 'postgres:namespace', 'kafka:namespace', 'zitadel:namespace', 'observability:namespace'],
    labels=['cluster'],
)

load('./infra/postgres/Tiltfile', 'postgres')
postgres()

load('./infra/kafka/Tiltfile', 'kafka')
kafka()

load('./infra/gateway/Tiltfile', 'gateway')
gateway()

load('./infra/observability/Tiltfile', 'observability')
observability()

load('./infra/zitadel/Tiltfile', 'zitadel')
zitadel()

# Serviços do perfil (ou do --only). Cada um precisa de apps/<s>/deploy/values.yaml.
load('./infra/services/Tiltfile', 'service', 'has_deploy', 'go_dev_base')
if any([os.path.exists('apps/%s/go.mod' % s) for s in services]):
    go_dev_base()
for s in services:
    if has_deploy(s):
        service(s)
    else:
        warn('%s ainda não tem apps/%s/deploy/values.yaml; ficou de fora.' % (s, s))

# Dados de exemplo (ADR 0086). Sem --seed, fica parado na tela do Tilt e roda
# com um clique, ou com `mise run seed`.
if 'identity' in services:
    local_resource(
        'seed',
        cmd='mise run seed',
        auto_init=cfg.get('seed', False),
        trigger_mode=TRIGGER_MODE_MANUAL,
        resource_deps=['identity', 'zitadel-config'],
        labels=['seed'],
    )
