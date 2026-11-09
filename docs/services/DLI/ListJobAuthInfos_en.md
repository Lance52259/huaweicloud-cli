# ListJobAuthInfos

This API is used to query cross-source authentication information.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v3/{{project_id}}/datasource/auth-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_info_name
    optional    string    query    Name of authentication information.
  --limit
    optional    integer    query    The default value is 100.
  --offset
    optional    integer    query    The default value is 0.
```

## Examples

```bash
hcloud DLI ListJobAuthInfos --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  auth_infos.[N].auth_info_name
    string    Username for logging in to the security cluster
  auth_infos.[N].certificate_location
    string    OBS path of the certificate specified during creation
  auth_infos.[N].create_time
    integer    Creation timestamp.
  auth_infos.[N].datasource_type
    string    Data source type
  auth_infos.[N].keystore_location
    string    OBS path of the keystore configuration file.
  auth_infos.[N].keytab
    string    OBS path of the keytab configuration file.
  auth_infos.[N].krb5_conf
    string    OBS path of the krb5 configuration file.
  auth_infos.[N].owner
    string    Username
  auth_infos.[N].truststore_location
    string    OBS path of the truststore configuration file.
  auth_infos.[N].update_time
    integer    Update timestamp.
  auth_infos.[N].user_name
    string    Password for logging in to the security cluster
  count
    integer    Number of authentication messages.
  is_success
    boolean    Whether the request is successful.
  message
    string    Request message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "connection_id": "503fc86a-5e60-4349-92c2-7e399404fa8a",
  "is_success": true,
  "message": "",
  "privileges": [
    {
      "applicant_project_id": "330e068af1334c9782f4226acc00a2e2",
      "object": "edsconnections.503fc86a-5e60-4349-92c2-7e399404fa8a",
      "privileges": [
        "BIND_QUEUE"
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.0001",
  "error_msg": "Connection 503fc86a-5e60-4349-92c2-7e399404fa8a is not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
