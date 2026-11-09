# UpdateJobAuthInfo

This API is used to update cross-source authentication information.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/datasource/auth-infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --auth_info_name
    required    string    body    Certificate Name
  --keystore_location
    optional    string    body    OBS path of the keystore configuration file
  --keystore_password
    optional    string    body    Password of the keystore configuration file
  --keytab
    optional    string    body    OBS path of the keytab configuration file
  --krb5_conf
    optional    string    body    Indicates the obs path of the krb5 configuration file.
  --password
    optional    string    body    New login password of the user security cluster
  --truststore_location
    optional    string    body    OBS path of the truststore configuration file
  --truststore_password
    optional    string    body    Password of the truststore configuration file
  --user_name
    optional    string    body    New user name for logging in to the user security cluster
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateJobAuthInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateJobAuthInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_info_name": "string",
    "keystore_location": "string",
    "keystore_password": "string",
    "keytab": "string",
    "krb5_conf": "string",
    "password": "string",
    "truststore_location": "string",
    "truststore_password": "string",
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateJobAuthInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "string"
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
