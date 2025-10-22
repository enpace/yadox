





## <a name="examples/helmchart/values.schema.json"></a>Pharos Helm Chart Values

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `alerting.receivers[].name` | `string` | Receiver name | `` | `false` |
| `alerting.receivers[].webhook_configs[].send_resolved` | `boolean` | Send resolved notifications | `` | `false` |
| `alerting.receivers[].webhook_configs[].url` | `string` | Webhook URL | `` | `false` |
| `alerting.route.child_routes[]` | `object[]` | Nested routes | `` | `false` |
| `alerting.route.continue` | `boolean` | Continue processing child routes | `` | `false` |
| `alerting.route.group_by[]` | `string[]` | Group by labels | `` | `false` |
| `alerting.route.receiver` | `string` | Default receiver name | `` | `false` |
| `caCertificates.configMapEnabled` | `boolean` | Enable CA certs ConfigMap creation | `` | `false` |
| `caCertificates.configMapName` | `string` | Name of existing CA certs ConfigMap | `` | `false` |
| `caCertificates.enabled` | `boolean` | Mount CA certs into reporter pod | `` | `false` |
| `controller.collector.queueSize` | `integer` | Collector queue size | `` | `false` |
| `controller.publisher.queueSize` | `integer` | Publisher queue size | `` | `false` |
| `controller.replicas` | `integer` | Controller replicas | `` | `false` |
| `controller.resources.limits` | `object` | See section: [See section: Resource limits for controller pods](#6c02aae92278cab7fbff975f34e3773f24f7ea6bb8fb9819b102f87d29068153) | `` | `false` |
| `controller.resources.requests` | `object` | See section: [See section: Resource requests for controller pods](#e88b70d3d4e2a6cd59af4dc03df21aa79f9e3f81646e11b5f0b62538e1e5e1d4) | `` | `false` |
| `enrichers.config` | `string` | Path to base enricher config | `` | `false` |
| `enrichers.configMap` | `string` | ConfigMap name for enrichers | `` | `false` |
| `enrichers.mappers.files` | `object` | External mapper files | `` | `false` |
| `enrichers.mappers.hbs` | `object` | Inline handlebars templates | `` | `false` |
| `enrichers.uiUrl` | `string` | URL to Pharos UI for visual enrichers (empty disables) | `` | `false` |
| `externalDatabase.secret` | `string` | Secret name containing DSN for external database | `` | `false` |
| `externalRedis.host` | `string` | External Redis host | `` | `false` |
| `externalRedis.port` | `integer` | External Redis port | `` | `false` |
| `image.foo.enabled` | `boolean` | Flag to enable or disable the item. | `true` | `false` |
| `image.foo.name` | `string` | The name of the item. | `` | `true` |
| `image.foo.settings` | `object` | See section: [See section: unknown](#8017e343edd8e899f330e1fcf3a98365233a0c69d02fd87947c6f378aa7fbcaa) | `` | `false` |
| `image.foo.version` | `string` | Version identifier. | `` | `true` |
| `image.pullPolicy` | `string` | Image pull policy | `` | `true` |
| `image.registry` | `string` | Registry for pharos image | `` | `true` |
| `image.repository` | `string` | Repository for pharos image | `` | `true` |
| `imagePullSecrets[].name` | `string` | Secret name | `` | `false` |
| `ingress.annotations` | `object` | Ingress annotations | `` | `false` |
| `ingress.className` | `string` | Ingress class name | `` | `false` |
| `ingress.enabled` | `boolean` | Enable ingress | `` | `false` |
| `ingress.host` | `string` | Ingress host | `` | `false` |
| `ingress.tls` | `boolean` | Enable TLS | `` | `false` |
| `ingress.tlsSecretName` | `string` | TLS secret name | `` | `false` |
| `jiralert.config.defaults` | `object` | Global default settings | `` | `false` |
| `jiralert.config.receivers[].name` | `string` |  | `` | `false` |
| `jiralert.config.receivers[].project` | `string` |  | `` | `false` |
| `jiralert.config.template` | `string` | Template file path | `` | `false` |
| `jiralert.enabled` | `boolean` | Enable Jiralert deployment | `` | `false` |
| `jiralert.extraArgs[]` | `string[]` | Extra CLI args for jiralert | `` | `false` |
| `jiralert.issueTemplate` | `string` | Inline JIRA template definitions | `` | `false` |
| `postgres.auth.database` | `string` |  | `` | `false` |
| `postgres.auth.password` | `string` |  | `` | `false` |
| `postgres.auth.postgresPassword` | `string` |  | `` | `false` |
| `postgres.auth.username` | `string` |  | `` | `false` |
| `postgres.dataDir` | `string` |  | `` | `false` |
| `postgres.enabled` | `boolean` | Deploy PostgreSQL | `` | `false` |
| `postgres.image.pullPolicy` | `string` |  | `` | `false` |
| `postgres.image.registry` | `string` |  | `` | `false` |
| `postgres.image.repository` | `string` |  | `` | `false` |
| `postgres.image.tag` | `string` |  | `` | `false` |
| `postgres.livenessProbe.enabled` | `boolean` |  | `` | `false` |
| `postgres.livenessProbe.failureThreshold` | `integer` |  | `` | `false` |
| `postgres.livenessProbe.initialDelaySeconds` | `integer` |  | `` | `false` |
| `postgres.livenessProbe.periodSeconds` | `integer` |  | `` | `false` |
| `postgres.livenessProbe.successThreshold` | `integer` |  | `` | `false` |
| `postgres.livenessProbe.timeoutSeconds` | `integer` |  | `` | `false` |
| `postgres.pgDir` | `string` |  | `` | `false` |
| `postgres.podManagementPolicy` | `string` |  | `` | `false` |
| `postgres.podSecurityContext.fsGroup` | `integer` |  | `` | `false` |
| `postgres.podSecurityContext.supplementalGroups[]` | `integer[]` |  | `` | `false` |
| `postgres.readinessProbe.enabled` | `boolean` |  | `` | `false` |
| `postgres.readinessProbe.failureThreshold` | `integer` |  | `` | `false` |
| `postgres.readinessProbe.initialDelaySeconds` | `integer` |  | `` | `false` |
| `postgres.readinessProbe.periodSeconds` | `integer` |  | `` | `false` |
| `postgres.readinessProbe.successThreshold` | `integer` |  | `` | `false` |
| `postgres.readinessProbe.timeoutSeconds` | `integer` |  | `` | `false` |
| `postgres.resources` | `object` |  | `` | `false` |
| `postgres.securityContext.allowPrivilegeEscalation` | `boolean` |  | `` | `false` |
| `postgres.securityContext.capabilities` | `object` | See section: [See section: unknown](#267461e521bc7f70f11cb6159193ce16606b172ab037e3a1c1dedac4bd9ae264) | `` | `false` |
| `postgres.securityContext.privileged` | `boolean` |  | `` | `false` |
| `postgres.securityContext.readOnlyRootFilesystem` | `boolean` |  | `` | `false` |
| `postgres.securityContext.runAsGroup` | `integer` |  | `` | `false` |
| `postgres.securityContext.runAsNonRoot` | `boolean` |  | `` | `false` |
| `postgres.securityContext.runAsUser` | `integer` |  | `` | `false` |
| `postgres.service.annotations` | `object` |  | `` | `false` |
| `postgres.service.clusterIP` | `unknown` |  | `` | `false` |
| `postgres.service.labels` | `object` |  | `` | `false` |
| `postgres.service.loadBalancerIP` | `unknown` |  | `` | `false` |
| `postgres.service.loadBalancerSourceRanges[]` | `string[]` |  | `` | `false` |
| `postgres.service.nodePort` | `unknown` |  | `` | `false` |
| `postgres.service.port` | `integer` |  | `` | `false` |
| `postgres.service.type` | `string` |  | `` | `false` |
| `postgres.serviceAccount.annotations` | `object` |  | `` | `false` |
| `postgres.serviceAccount.create` | `boolean` |  | `` | `false` |
| `postgres.serviceAccount.name` | `string` |  | `` | `false` |
| `postgres.startupProbe.enabled` | `boolean` |  | `` | `false` |
| `postgres.startupProbe.failureThreshold` | `integer` |  | `` | `false` |
| `postgres.startupProbe.initialDelaySeconds` | `integer` |  | `` | `false` |
| `postgres.startupProbe.periodSeconds` | `integer` |  | `` | `false` |
| `postgres.startupProbe.successThreshold` | `integer` |  | `` | `false` |
| `postgres.startupProbe.timeoutSeconds` | `integer` |  | `` | `false` |
| `postgres.storage.accessModes[]` | `string[]` |  | `` | `false` |
| `postgres.storage.annotations` | `object` |  | `` | `false` |
| `postgres.storage.className` | `unknown` |  | `` | `false` |
| `postgres.storage.keepPvc` | `boolean` |  | `` | `false` |
| `postgres.storage.labels` | `object` |  | `` | `false` |
| `postgres.storage.requestedSize` | `string` |  | `` | `false` |
| `postgres.storage.volumeName` | `string` |  | `` | `false` |
| `postgres.updateStrategyType` | `string` |  | `` | `false` |
| `priorityScannerPod.enabled` | `boolean` | Enable priority scanner pod | `` | `false` |
| `prometheus.auth.password` | `string` | Basic auth password | `` | `false` |
| `prometheus.auth.token` | `string` | Bearer token | `` | `false` |
| `prometheus.auth.username` | `string` | Basic auth username | `` | `false` |
| `prometheus.authFromSecret.enabled` | `boolean` | Enable reading auth from secret | `` | `false` |
| `prometheus.authFromSecret.existingSecret` | `string` | Secret name | `` | `false` |
| `prometheus.authFromSecret.passwordKey` | `string` | Key for password | `` | `false` |
| `prometheus.authFromSecret.tokenKey` | `string` | Key for token | `` | `false` |
| `prometheus.authFromSecret.usernameKey` | `string` | Key for username | `` | `false` |
| `prometheus.contextLabels` | `string` | Comma separated labels to add to context | `` | `false` |
| `prometheus.interval` | `string` | Poll interval (duration) | `` | `false` |
| `prometheus.query` | `string` | Prometheus query to get images | `` | `false` |
| `prometheus.ttl` | `string` | Scan result TTL (duration) | `` | `false` |
| `prometheus.url` | `string` | Prometheus server URL | `` | `false` |
| `redis.auth` | `unknown` | Enable Redis AUTH or auth config | `` | `false` |
| `redis.enabled` | `boolean` | Deploy Redis | `` | `false` |
| `redis.replicas` | `integer` | Replica count | `` | `false` |
| `role.create` | `boolean` | Create Role | `` | `false` |
| `scannerPod.enabled` | `boolean` | Enable scanner pod | `` | `false` |
| `scheduler.resources.limits` | `object` | See section: [See section: Resource limits for scheduler pods](#10ed13b22512a8da8f899a0df6004682b932ac0979ccb2da35b2be5f35ad7a93) | `` | `false` |
| `scheduler.resources.requests` | `object` | See section: [See section: Resource requests for scheduler pods](#d953ab225ba24b5b3bbbadfb291dcbdd5afa02d84a4bee94ae35c3c8001e86b2) | `` | `false` |
| `service.port` | `integer` | Service port | `` | `false` |
| `serviceAccount.create` | `boolean` | Create ServiceAccount | `` | `false` |



## <a name="267461e521bc7f70f11cb6159193ce16606b172ab037e3a1c1dedac4bd9ae264"></a>unknown

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `drop[]` | `string[]` |  | `` | `false` |



## <a name="6c02aae92278cab7fbff975f34e3773f24f7ea6bb8fb9819b102f87d29068153"></a>Resource limits for controller pods

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `cpu` | `string` | CPU limit | `` | `false` |
| `memory` | `string` | Memory limit | `` | `false` |



## <a name="e88b70d3d4e2a6cd59af4dc03df21aa79f9e3f81646e11b5f0b62538e1e5e1d4"></a>Resource requests for controller pods

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `cpu` | `string` | CPU request | `` | `false` |
| `memory` | `string` | Memory request | `` | `false` |



## <a name="8017e343edd8e899f330e1fcf3a98365233a0c69d02fd87947c6f378aa7fbcaa"></a>unknown

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `replicas` | `integer` |  | `1` | `true` |



## <a name="10ed13b22512a8da8f899a0df6004682b932ac0979ccb2da35b2be5f35ad7a93"></a>Resource limits for scheduler pods

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `cpu` | `string` | CPU limit | `` | `false` |
| `memory` | `string` | Memory limit | `` | `false` |



## <a name="d953ab225ba24b5b3bbbadfb291dcbdd5afa02d84a4bee94ae35c3c8001e86b2"></a>Resource requests for scheduler pods

| Key | Type | Description | Default | Required |
|-----|------|-------------|---------|----------|
| `cpu` | `string` | CPU request | `` | `false` |
| `memory` | `string` | Memory request | `` | `false` |

