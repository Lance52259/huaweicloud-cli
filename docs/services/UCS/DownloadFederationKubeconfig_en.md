# DownloadFederationKubeconfig

This API is used to download the kubeconfig file after the federation is enabled for a fleet and the federation connection is created.

- Service: UCS (UCS)
- API Version: v1
- Request: `POST /v1/clustergroups/{{clustergroupid}}/kubeconfig`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clustergroupid
    required    string    path    Fleet ID
  --duration
    required    integer    body    Validity period of a kubeconfig certificate
```

## Examples

```bash
hcloud UCS DownloadFederationKubeconfig --cli-profile=profileName --clustergroupid=value --duration=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    API type. The value is fixed at **Config** and cannot be changed.
  apiVersion
    string    API version. The value is fixed at **v1** and cannot be changed.
  clusters.[N].name
    string    Cluster name
  clusters.[N].cluster.server
    string    Server address
  clusters.[N].cluster.certificate-authority-data
    string    Certificate authorization data
  clusters.[N].cluster.insecure-skip-tls-verify
    string    Whether to skip server certificate verification
  users.[N].name
    string    User name
  users.[N].user.client-certificate-data
    string    Client certificate
  users.[N].user.client-key-data
    string    PEM encoding data from the TLS client key file
  users.[N].user.token
    string    Authentication token
  contexts.[N].name
    string    Context name
  contexts.[N].context.cluster
    string    Cluster context
  contexts.[N].context.user
    string    User context
  current-context
    string    Current context
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v1",
  "clusters": [
    {
      "cluster": {
        "certificate-authority-data": "",
        "server": "https://ip:port"
      },
      "name": "cluster-demo"
    }
  ],
  "contexts": [
    {
      "context": {
        "cluster": "cluster-demo",
        "user": "user"
      },
      "name": "demo"
    }
  ],
  "current-context": "demo",
  "kind": "Config",
  "users": [
    {
      "name": "user",
      "user": {
        "client-certificate-data": "",
        "client-key-data": "",
        "token": ""
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
