# BatchResetPassword

This API is used to change the passwords of the source and destination databases after a task is started.

- Service: DRS (DRS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/jobs/batch-modify-pwd`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].db_password
    required    string    body    Database password.
  --jobs.[N].end_point_type
    required    string    body    Type. so indicates the source database. ta: indicates the destination database.
  --jobs.[N].job_id
    required    string    body    Task ID.
  --jobs.[N].kerberos.domain_name
    optional    string    body    Domain name.
  --jobs.[N].kerberos.key_tab_file
    optional    string    body    Key file.
  --jobs.[N].kerberos.krb5_conf_file
    optional    string    body    krb5 configuration file.
  --jobs.[N].kerberos.user_principal
    optional    string    body    Kerberos user object.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchResetPassword/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchResetPassword/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "db_password": "string",
        "end_point_type": "so",
        "job_id": "string",
        "kerberos": {
          "domain_name": "string",
          "key_tab_file": "string",
          "krb5_conf_file": "string",
          "user_principal": "string"
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchResetPassword/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Status.
  results.[N].end_point_type
    string    Source database: so. Destination database: ta.
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "results": [
    {
      "end_point_type": "so",
      "id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "status": "success"
    },
    {
      "end_point_type": "ta",
      "id": "8d0e8e36-a618-490d-8a46-8c61ac9jb502",
      "status": "success"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
