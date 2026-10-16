# CreateAutopilotKubernetesClusterCert

This API is used to obtain the certificate of a cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/clustercert`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --duration
    required    integer    body    **Definition** 
    How long a cluster certificate is valid 
    **Constraints** 
    N/A 
    **Range** 
    -1 or 1 to 1827 
    > - The minimum value is **1** day and the maximum value is **1827** days (5 years). For example, if there is one leap year within the five-year period, the maximum value is **1826** days. 
    > - If the value is set **-1**, the maximum value (5 years) will be used. 
    
    **Default Value** 
    N/A
```

## Examples

```bash
hcloud CCE CreateAutopilotKubernetesClusterCert/v3 --cli-profile=profileName --project_id=value --cluster_id=value --duration=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition** 
    API type 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    Config
  apiVersion
    string    **Definition** 
    API version 
    **Constraints** 
    The value cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v1
  preferences
    object    **Definition** 
    This field is not in use. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    Empty
  clusters.[N].name
    string    Cluster name.
    - If **publicIp** does not exist (that is, no VM EIP exists), there is only one cluster in the cluster list, and the value of this parameter is **internalCluster**.
    - If **publicIp** exists (that is, the EIP exists), there are at least two clusters in the cluster list, and the value of this parameter is **externalCluster**.
  clusters.[N].cluster.server
    string    **Definition** 
    Server address 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  clusters.[N].cluster.certificate-authority-data
    string    **Definition** 
    Certificate authorization data 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  clusters.[N].cluster.insecure-skip-tls-verify
    boolean    **Definition** 
    Whether to skip server certificate verification. 
    **Constraints** 
    N/A
    **Range** 
    - **true**: Server certificate verification is skipped. 
    - **false**: The server certificate is verified. 
    
    **Default Value** 
    If the cluster type is **externalCluster**, the value is **true**.
  users.[N].name
    string    **Definition** 
    Name 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    user
  users.[N].user.client-certificate-data
    string    **Definition** 
    Client certificate 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  users.[N].user.client-key-data
    string    **Definition** 
    PEM encoding data from the TLS client key file 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  contexts.[N].name
    string    Context name.
    - If **publicIp** does not exist (that is, no VM EIP exists), there is only one cluster in the cluster list, and the value of this parameter is **internal**.
    - If **publicIp** exists (that is, the EIP exists), there are at least two clusters in the cluster list, and the value of this field for all extension contexts is **external**.
  contexts.[N].context.cluster
    string    **Definition** 
    Cluster context 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  contexts.[N].context.user
    string    **Definition** 
    User context 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  current-context
    string    **Definition** 
    Current context 
    **Constraints** 
    N/A 
    **Range** 
    - **external**: public network access 
    - **internal**: private network access **Default Value** 
    - If **publicIp** (a VM's EIP) is present, the value is **external**. 
    - If **publicIp** is not present, the value is **internal**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "clusters": [
    {
      "cluster": {
        "certificate-authority-data": "Q2VydGlmaWNhdGU6******FTkQgQ0VSVElGSUNBVEUtLS0tLQo=",
        "server": "https://192.168.1.7:5443"
      },
      "name": "internalCluster"
    }
  ],
  "contexts": [
    {
      "context": {
        "cluster": "internalCluster",
        "user": "user"
      },
      "name": "internal"
    }
  ],
  "current-context": "internal",
  "kind": "Config",
  "preferences": {},
  "users": [
    {
      "name": "user",
      "user": {
        "client-certificate-data": "LS0tLS1CRUdJTiBDR******QVRFLS0tLS0K",
        "client-key-data": "LS0tLS1CRUdJTi******BLRVktLS0tLQo="
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
