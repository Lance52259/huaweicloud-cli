# CreateKeyStore

- "This API is used to create a dedicated tenant keystore. Keys are stored in a Dedicated HSM instance."

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/keystores`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keystore_alias
    required    string    body    Alias of the dedicated keystore. The value contains 1 to 255 characters, matches the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**, and must be unique.
  --cluster_id
    optional    string    body    Cluster ID. If a Dedicated HSM is used, the **cluster_id** is **hsm_cluster_id**. If a CDMS is used, the **cluster_id** is **cdms_cluster_id**.
  --hsm_ca_cert
    optional    string    body    CA certificate of the Dedicated HSM cluster
  --hsm_cluster_id
    optional    string    body    ID of the Dedicated HSM cluster. Ensure that no dedicated keystores are created in the current cluster.
  --keystore_type
    optional    string    body    Dedicated keystore cluster type. **1** indicates Dedicated HSM cluster, **2** indicates CDMS cluster, and **0** indicates the original KMS cluster.
  --proxy_access_key_id
    optional    string    body    **Definition**
    (Mandatory) Secret ID for accessing XKS-Proxy. This parameter is supported only by XKS keystores.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_secret_access_key
    optional    string    body    **Definition**
    (Mandatory) Secret key for accessing XKS-Proxy. This parameter is supported only by XKS keystores.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_uri_endpoint
    optional    string    body    **Definition**
    (Optional) XKS-Proxy domain name. This parameter is supported only by XKS keystores.
    **Constraints**
    ^https:\/\/[^\s]+
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_uri_path
    optional    string    body    **Definition**
    (Mandatory) XKS-Proxy path prefix. This parameter is supported only by XKS keystores.
    **Constraints**
    ^\/(?:[a-zA-Z0-9\/_-]{0,127})$
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_vpc_endpoint_service_name
    optional    string    body    **Definition**
    (Mandatory) XKS-Proxy endpoint service name. This parameter is supported only by XKS keystores.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_vpc_endpoint_service_owner
    optional    string    body    **Definition**
    (Mandatory) Account to which the endpoint service belongs. This parameter is supported only by XKS keystores.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateKeyStore --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateKeyStore --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_id": "string",
    "hsm_ca_cert": "string",
    "hsm_cluster_id": "string",
    "keystore_alias": "string",
    "keystore_type": "DEFAULT",
    "proxy_access_key_id": "string",
    "proxy_secret_access_key": "string",
    "proxy_uri_endpoint": "string",
    "proxy_uri_path": "string",
    "proxy_vpc_endpoint_service_name": "string",
    "proxy_vpc_endpoint_service_owner": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateKeyStore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keystore.keystore_id
    string    Keystore ID
  keystore.domain_id
    string    User domain ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keystore": {
    "domain_id": "b168fe00ff56492495a7d22974df2d0b",
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
