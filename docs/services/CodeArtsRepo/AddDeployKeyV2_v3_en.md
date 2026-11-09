# AddDeployKeyV2

Adding a Deployment Key

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v3
- Request: `POST /v2/repositories/{{repository_id}}/deploy-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    Warehouse Primary Key ID
  --application
    required    string    body    Source of the SSH Key Used for Deployment
  --can_push
    required    boolean    body    Can the SSH Key Used for Deployment Push Code?
  --key
    required    string    body    SSH key used for deployment
  --key_title
    required    string    body    Name of the SSH key used for deployment
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application": "string",
    "can_push": true,
    "key": "string",
    "key_title": "string"
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo AddDeployKeyV2/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error.code
    string    Error Codes
  error.message
    string    Error message
  result.can_push
    boolean    Whether to allow push
  result.created_at
    string    Deployment Key Creation Time
  result.key
    string    Deploy Keys
  result.key_id
    string    Deployment Key ID
  result.key_title
    string    Deployment Key Name
  status
    string    Status code in a response
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAxxxxxxxxxxxxx",
    "key_id": "1034546",
    "key_title": "z00464114@SZXG4Z004641141"
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
