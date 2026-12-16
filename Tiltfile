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

config.define_string('profile')
config.define_string('only')
cfg = config.parse()

PROFILE = cfg.get('profile', 'base')
ONLY = [s.strip() for s in cfg.get('only', '').split(',') if s.strip()]

# Perfis (ADR 0084). A infraestrutura entra em todos; a lista diz os serviços.
BASE = ['identity', 'organization']
PROFILES = {
    'infra': [],
    'base': BASE,
    'doacao': BASE + ['inventory', 'donation', 'payment'],
    'tudo': BASE + [
        'beneficiary', 'campaign', 'donation', 'inventory', 'notification',
        'payment', 'reputation', 'search', 'volunteer',
    ],
}
if PROFILE not in PROFILES:
    fail('Perfil desconhecido: %s. Use um destes: %s' % (PROFILE, ', '.join(PROFILES.keys())))

services = ONLY if ONLY else PROFILES[PROFILE]
print('Perfil: %s · serviços: %s' % (PROFILE, ', '.join(services) or 'nenhum'))
