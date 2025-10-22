









## <a name="examples/helmchart/values.schema.json"></a>Pharos Helm Chart Values

Referenced by Schema ID: <a href="#"></a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `alerting.receivers[].name` | `string` | Receiver name |  | `false` |  |
| `alerting.receivers[].webhook_configs[].send_resolved` | `boolean` | Send resolved notifications |  | `false` |  |
| `alerting.receivers[].webhook_configs[].url` | `string` | Webhook URL |  | `false` |  |
| `alerting.route` | `object` | [alerting.route](#7e23563bda966e1a64beb0aefc307dee43538b8c60cab9a6e136029579407e3b) |  | `false` |  |
| `caCertificates.configMapEnabled` | `boolean` | Enable CA certs ConfigMap creation |  | `false` |  |
| `caCertificates.configMapName` | `string` | Name of existing CA certs ConfigMap |  | `false` |  |
| `caCertificates.enabled` | `boolean` | Mount CA certs into reporter pod |  | `false` |  |
| `controller.collector` | `object` | [controller.collector](#16073839309359a9ec90b729c1fb56d8b2f9458c566406abecb7ad995e51b637) |  | `false` |  |
| `controller.publisher` | `object` | [controller.publisher](#401d33198791f650ad476ed559af6c56b90aef91959490a41c9da98e92a4d2be) |  | `false` |  |
| `controller.replicas` | `integer` | Controller replicas |  | `false` |  |
| `controller.resources` | `object` | [controller.resources](#90f9f0a1ce92c2403fe644f6334a8a302e64f536db3e90df1ffbb3f1a2574781) |  | `false` |  |
| `enrichers.config` | `string` | Path to base enricher config |  | `false` |  |
| `enrichers.configMap` | `string` | ConfigMap name for enrichers |  | `false` |  |
| `enrichers.mappers` | `object` | [enrichers.mappers](#fe749e2e13f17c144f1bb9bcc34c633e88ae87ea56a01f596046539e7bb679a2) |  | `false` |  |
| `enrichers.uiUrl` | `string` | URL to Pharos UI for visual enrichers (empty disables) |  | `false` |  |
| `externalDatabase.secret` | `string` | Secret name containing DSN for external database |  | `false` |  |
| `externalRedis.host` | `string` | External Redis host |  | `false` |  |
| `externalRedis.port` | `integer` | External Redis port |  | `false` |  |
| `image.foo` | `object` | [Example Schema](#examples/helmchart/foo.schema.json) |  | `false` |  |
| `image.pullPolicy` | `string` | Image pull policy |  | `true` |  |
| `image.registry` | `string` | Registry for pharos image |  | `true` |  |
| `image.repository` | `string` | Repository for pharos image |  | `true` |  |
| `imagePullSecrets[].name` | `string` | Secret name |  | `false` |  |
| `ingress.annotations` | `object` | Ingress annotations |  | `false` |  |
| `ingress.className` | `string` | Ingress class name |  | `false` |  |
| `ingress.enabled` | `boolean` | Enable ingress |  | `false` |  |
| `ingress.host` | `string` | Ingress host |  | `false` |  |
| `ingress.tls` | `boolean` | Enable TLS |  | `false` |  |
| `ingress.tlsSecretName` | `string` | TLS secret name |  | `false` |  |
| `jiralert.config` | `object` | [Jiralert configuration file contents](#0b9d1b3ee17bbb3cb8519d7169bc1511a9ec0296b00de5edd27884bb56b83fc9) |  | `false` |  |
| `jiralert.enabled` | `boolean` | Enable Jiralert deployment |  | `false` |  |
| `jiralert.extraArgs[]` | `string[]` | Extra CLI args for jiralert |  | `false` |  |
| `jiralert.issueTemplate` | `string` | Inline JIRA template definitions |  | `false` |  |
| `postgres.auth` | `object` | [postgres.auth](#cf1e9b8734bafafb2bed2f380e1d58c26b9000faea599573002fb34b51b15941) |  | `false` |  |
| `postgres.dataDir` | `string` |  |  | `false` |  |
| `postgres.enabled` | `boolean` | Deploy PostgreSQL |  | `false` |  |
| `postgres.image` | `object` | [postgres.image](#df162de5f4e8b01560a3f997cd8f6f24efbec775a04fb8133d276ac6c02c14eb) |  | `false` |  |
| `postgres.livenessProbe` | `object` | [postgres.livenessProbe](#65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02) |  | `false` |  |
| `postgres.pgDir` | `string` |  |  | `false` |  |
| `postgres.podManagementPolicy` | `string` |  |  | `false` |  |
| `postgres.podSecurityContext` | `object` | [postgres.podSecurityContext](#af2a21e0c49f7b5f19356c5c16782524e731e3791ccc5f46a59d2542a0a5fa34) |  | `false` |  |
| `postgres.readinessProbe` | `object` | [postgres.readinessProbe](#65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02) |  | `false` |  |
| `postgres.resources` | `object` |  |  | `false` |  |
| `postgres.securityContext` | `object` | [postgres.securityContext](#77906215c85bb25ff4a09c6e9eff933cfdc642a3e216b32cc27398d3871f5cd1) |  | `false` |  |
| `postgres.service` | `object` | [postgres.service](#58a6554a3336c2a88493003cdda6e2d6649146fe170659498af8a6aef17ab0d9) |  | `false` |  |
| `postgres.serviceAccount` | `object` | [postgres.serviceAccount](#1e83abfeea4699b49fc661613d500238a433ecfa9c3dbaccc3c0705d761ceddb) |  | `false` |  |
| `postgres.startupProbe` | `object` | [postgres.startupProbe](#65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02) |  | `false` |  |
| `postgres.storage` | `object` | [postgres.storage](#7ca6179c6bc9a79dd310c921290e932791d6a13d7bcc221fb85efcbf3e369bae) |  | `false` |  |
| `postgres.updateStrategyType` | `string` |  |  | `false` |  |
| `priorityScannerPod.enabled` | `boolean` | Enable priority scanner pod |  | `false` |  |
| `prometheus.auth` | `object` | [prometheus.auth](#8866942597328b528486c94b56a01b1642bd6ec870bb319085cdcab95febbda9) |  | `false` |  |
| `prometheus.authFromSecret` | `object` | [prometheus.authFromSecret](#863fed7e0545f61d05589aac4db751a72f0dd45dc19ffcf8a3e14a3286071646) |  | `false` |  |
| `prometheus.contextLabels` | `string` | Comma separated labels to add to context |  | `false` |  |
| `prometheus.interval` | `string` | Poll interval (duration) |  | `false` |  |
| `prometheus.query` | `string` | Prometheus query to get images |  | `false` |  |
| `prometheus.ttl` | `string` | Scan result TTL (duration) |  | `false` |  |
| `prometheus.url` | `string` | Prometheus server URL |  | `false` |  |
| `redis.auth` | `unknown` | Enable Redis AUTH or auth config |  | `false` |  |
| `redis.enabled` | `boolean` | Deploy Redis |  | `false` |  |
| `redis.replicas` | `integer` | Replica count |  | `false` |  |
| `role.create` | `boolean` | Create Role |  | `false` |  |
| `scannerPod.enabled` | `boolean` | Enable scanner pod |  | `false` |  |
| `scheduler.resources` | `object` | [scheduler.resources](#6070ce30f50c4fe33fbf225abba029f0ee0f5a54353e050cae5311eef14a66b9) |  | `false` |  |
| `service.port` | `integer` | Service port |  | `false` |  |
| `serviceAccount.create` | `boolean` | Create ServiceAccount |  | `false` |  |



## <a name="16073839309359a9ec90b729c1fb56d8b2f9458c566406abecb7ad995e51b637"></a>controller.collector

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `queueSize` | `integer` | Collector queue size |  | `false` |  |



## <a name="401d33198791f650ad476ed559af6c56b90aef91959490a41c9da98e92a4d2be"></a>controller.publisher

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `queueSize` | `integer` | Publisher queue size |  | `false` |  |



## <a name="90f9f0a1ce92c2403fe644f6334a8a302e64f536db3e90df1ffbb3f1a2574781"></a>controller.resources

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `limits.cpu` | `string` | CPU limit |  | `false` |  |
| `limits.memory` | `string` | Memory limit |  | `false` |  |
| `requests.cpu` | `string` | CPU request |  | `false` |  |
| `requests.memory` | `string` | Memory request |  | `false` |  |



## <a name="0b9d1b3ee17bbb3cb8519d7169bc1511a9ec0296b00de5edd27884bb56b83fc9"></a>Jiralert configuration file contents

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `defaults` | `object` | Global default settings |  | `false` |  |
| `receivers[].name` | `string` |  |  | `false` |  |
| `receivers[].project` | `string` |  |  | `false` |  |
| `template` | `string` | Template file path |  | `false` |  |



## <a name="7ca6179c6bc9a79dd310c921290e932791d6a13d7bcc221fb85efcbf3e369bae"></a>postgres.storage

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `accessModes[]` | `string[]` |  |  | `false` |  |
| `annotations` | `object` |  |  | `false` |  |
| `className` | `unknown` |  |  | `false` |  |
| `keepPvc` | `boolean` |  |  | `false` |  |
| `labels` | `object` |  |  | `false` |  |
| `requestedSize` | `string` |  |  | `false` |  |
| `volumeName` | `string` |  |  | `false` |  |



## <a name="af2a21e0c49f7b5f19356c5c16782524e731e3791ccc5f46a59d2542a0a5fa34"></a>postgres.podSecurityContext

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `fsGroup` | `integer` |  |  | `false` |  |
| `supplementalGroups[]` | `integer[]` |  |  | `false` |  |



## <a name="58a6554a3336c2a88493003cdda6e2d6649146fe170659498af8a6aef17ab0d9"></a>postgres.service

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `annotations` | `object` |  |  | `false` |  |
| `clusterIP` | `unknown` |  |  | `false` |  |
| `labels` | `object` |  |  | `false` |  |
| `loadBalancerIP` | `unknown` |  |  | `false` |  |
| `loadBalancerSourceRanges[]` | `string[]` |  |  | `false` |  |
| `nodePort` | `unknown` |  |  | `false` |  |
| `port` | `integer` |  |  | `false` |  |
| `type` | `string` |  |  | `false` |  |



## <a name="cf1e9b8734bafafb2bed2f380e1d58c26b9000faea599573002fb34b51b15941"></a>postgres.auth

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `database` | `string` |  |  | `false` |  |
| `password` | `string` |  |  | `false` |  |
| `postgresPassword` | `string` |  |  | `false` |  |
| `username` | `string` |  |  | `false` |  |



## <a name="1e83abfeea4699b49fc661613d500238a433ecfa9c3dbaccc3c0705d761ceddb"></a>postgres.serviceAccount

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `annotations` | `object` |  |  | `false` |  |
| `create` | `boolean` |  |  | `false` |  |
| `name` | `string` |  |  | `false` |  |



## <a name="65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02"></a>postgres.readinessProbe

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `enabled` | `boolean` |  |  | `false` |  |
| `failureThreshold` | `integer` |  |  | `false` |  |
| `initialDelaySeconds` | `integer` |  |  | `false` |  |
| `periodSeconds` | `integer` |  |  | `false` |  |
| `successThreshold` | `integer` |  |  | `false` |  |
| `timeoutSeconds` | `integer` |  |  | `false` |  |



## <a name="77906215c85bb25ff4a09c6e9eff933cfdc642a3e216b32cc27398d3871f5cd1"></a>postgres.securityContext

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `allowPrivilegeEscalation` | `boolean` |  |  | `false` |  |
| `capabilities.drop[]` | `string[]` |  |  | `false` |  |
| `privileged` | `boolean` |  |  | `false` |  |
| `readOnlyRootFilesystem` | `boolean` |  |  | `false` |  |
| `runAsGroup` | `integer` |  |  | `false` |  |
| `runAsNonRoot` | `boolean` |  |  | `false` |  |
| `runAsUser` | `integer` |  |  | `false` |  |



## <a name="df162de5f4e8b01560a3f997cd8f6f24efbec775a04fb8133d276ac6c02c14eb"></a>postgres.image

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `pullPolicy` | `string` |  |  | `false` |  |
| `registry` | `string` |  |  | `false` |  |
| `repository` | `string` |  |  | `false` |  |
| `tag` | `string` |  |  | `false` |  |



## <a name="65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02"></a>postgres.startupProbe

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `enabled` | `boolean` |  |  | `false` |  |
| `failureThreshold` | `integer` |  |  | `false` |  |
| `initialDelaySeconds` | `integer` |  |  | `false` |  |
| `periodSeconds` | `integer` |  |  | `false` |  |
| `successThreshold` | `integer` |  |  | `false` |  |
| `timeoutSeconds` | `integer` |  |  | `false` |  |



## <a name="65d930d1ae28735fdefc0d8cdb21f975cb24cddc38b5caf4072b5e8a639efd02"></a>postgres.livenessProbe

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `enabled` | `boolean` |  |  | `false` |  |
| `failureThreshold` | `integer` |  |  | `false` |  |
| `initialDelaySeconds` | `integer` |  |  | `false` |  |
| `periodSeconds` | `integer` |  |  | `false` |  |
| `successThreshold` | `integer` |  |  | `false` |  |
| `timeoutSeconds` | `integer` |  |  | `false` |  |



## <a name="6070ce30f50c4fe33fbf225abba029f0ee0f5a54353e050cae5311eef14a66b9"></a>scheduler.resources

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `limits.cpu` | `string` | CPU limit |  | `false` |  |
| `limits.memory` | `string` | Memory limit |  | `false` |  |
| `requests.cpu` | `string` | CPU request |  | `false` |  |
| `requests.memory` | `string` | Memory request |  | `false` |  |



## <a name="fe749e2e13f17c144f1bb9bcc34c633e88ae87ea56a01f596046539e7bb679a2"></a>enrichers.mappers

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `files` | `object` | External mapper files |  | `false` |  |
| `hbs` | `object` | Inline handlebars templates |  | `false` |  |



## <a name="examples/helmchart/foo.schema.json"></a>Example Schema

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `enabled` | `boolean` | Flag to enable or disable the item. | `true` | `false` |  |
| `name` | `string` | The name of the item. |  | `true` |  |
| `settings.replicas` | `integer` |  | `1` | `true` |  |
| `version` | `string` | Version identifier. |  | `true` | <ul><li>`v1.0`</li><li>`v2.0`</li></ul> |



## <a name="8866942597328b528486c94b56a01b1642bd6ec870bb319085cdcab95febbda9"></a>prometheus.auth

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `password` | `string` | Basic auth password |  | `false` |  |
| `token` | `string` | Bearer token |  | `false` |  |
| `username` | `string` | Basic auth username |  | `false` |  |



## <a name="863fed7e0545f61d05589aac4db751a72f0dd45dc19ffcf8a3e14a3286071646"></a>prometheus.authFromSecret

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `enabled` | `boolean` | Enable reading auth from secret |  | `false` |  |
| `existingSecret` | `string` | Secret name |  | `false` |  |
| `passwordKey` | `string` | Key for password |  | `false` |  |
| `tokenKey` | `string` | Key for token |  | `false` |  |
| `usernameKey` | `string` | Key for username |  | `false` |  |



## <a name="7e23563bda966e1a64beb0aefc307dee43538b8c60cab9a6e136029579407e3b"></a>alerting.route

Referenced by Schema ID: <a href="#examples/helmchart/values.schema.json">examples/helmchart/values.schema.json</a>

| Key | Type | Description | Default | Required | Examples |
|-----|------|-------------|---------|----------|----------|
| `child_routes[]` | `object[]` | Nested routes |  | `false` |  |
| `continue` | `boolean` | Continue processing child routes |  | `false` |  |
| `group_by[]` | `string[]` | Group by labels |  | `false` |  |
| `receiver` | `string` | Default receiver name |  | `false` |  |

