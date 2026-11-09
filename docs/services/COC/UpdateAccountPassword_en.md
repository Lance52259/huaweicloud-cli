# UpdateAccountPassword

rewrite password change result.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/account-mgmt/accounts/password/update`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --instance_type
    required    string    body    instance type
  --password_change_result.[N].account_name
    required    string    body    account name
  --password_change_result.[N].detail
    required    string    body    detail
  --password_change_result.[N].plan_id
    required    string    body    plan id
  --password_change_result.[N].resource_id
    required    string    body    resource id
  --password_change_result.[N].status_code
    required    string    body    status code
  --resource_provider
    required    string    body    resource provider
  --resource_type
    required    string    body    resource type
  --vendor
    required    string    body    vendor
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateAccountPassword --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateAccountPassword --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_type": "linux",
    "password_change_result": [
      {
        "account_name": "root",
        "detail": "{\"errCode\": \"DBS.200824\",\"externalMessage\": \"The database account does not exist.\"}",
        "plan_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "resource_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "status_code": "200"
      }
    ],
    "resource_provider": "ecs",
    "resource_type": "cloudservers",
    "vendor": "HuaweiCloud"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateAccountPassword --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  provider_code
    string    provider code
  error_code
    string    Request response code, the value ranges from 0000 to 9999. In normal cases, the value is 0
  error_msg
    string    Request response description
  data
    string    Response data
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "success",
  "error_code": 0,
  "error_msg": "",
  "provider_code": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
