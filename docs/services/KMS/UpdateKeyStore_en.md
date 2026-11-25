# UpdateKeyStore

Only XKS keystores support access credential update.

- Service: KMS (KMS)
- API Version: v2
- Request: `PUT /v1.0/{{project_id}}/keystores/{{keystore_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --keystore_id
    required    string    path    **Definition**
    Keystore ID.
    **Constraints**
    The value must match the regular expression **[0-9a-z]{8}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{4}-[0-9a-z]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --proxy_access_key_id
    required    string    body    Secret ID for accessing XKS-Proxy.
  --proxy_secret_access_key
    required    string    body    Secret Key for accessing XKS-Proxy
```

## Examples

```bash
hcloud KMS UpdateKeyStore --cli-profile=profileName --project_id=value --keystore_id=value --proxy_access_key_id=value --proxy_secret_access_key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  keystore.keystore_id
    string    Keystore ID
  keystore.keystore_state
    string    Keystore status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keystore": {
    "keystore_id": "bb6a3d22-dc93-47ac-b5bd-88df7ad35f1e",
    "keystore_state": "3"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
