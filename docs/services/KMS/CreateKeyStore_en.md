# CreateKeyStore

- "This API is used to create a dedicated tenant keystore. Keys are stored in a Dedicated HSM instance."

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/keystores`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

1. Run `hcloud KMS CreateKeyStore --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateKeyStore --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_id": "value",
    "hsm_ca_cert": "value",
    "hsm_cluster_id": "value",
    "keystore_alias": "value",
    "keystore_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KMS CreateKeyStore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
