# ShowKeyStore

This API is used to obtain a dedicated keystore.

- Service: KMS (KMS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/keystores/{{keystore_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keystore_id
    required    string    path    Keystore ID
```

## Examples

```bash
hcloud KMS ShowKeyStore --cli-profile=profileName --project_id=value --keystore_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keystore.keystore_id
    string    Keystore ID
  keystore.domain_id
    string    User domain ID
  keystore.keystore_alias
    string    Keystore alias
  keystore.keystore_type
    string    Keystore type
  keystore.hsm_cluster_id
    string    Dedicated HSM cluster ID. Ensure that no dedicated keystores are created in the current cluster.
  keystore.create_time
    string    Keystore creation time, which is a UTC timestamp.
  keystore.cluster_id
    string    Cluster ID. If a Dedicated HSM is used, the **cluster_id** is **hsm_cluster_id**. If a CDMS is used, the **cluster_id** is **cdms_cluster_id**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keystore": {
    "create_time": 1581507580000,
    "domain_id": "b168fe00ff56492495a7d22974df2d0b",
    "hsm_cluster_id": "cluster_id",
    "keystore_alias": "test",
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "keystore_type": "typetest"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
