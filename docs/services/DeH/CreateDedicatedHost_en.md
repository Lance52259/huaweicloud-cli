# CreateDedicatedHost

This API is used to allocate one or more DeHs and set required parameters, such as the flavor, AZ, and quantity.

- Service: DeH (DeH)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dedicated-hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    -
  --host_type
    required    string    body    -
  --name
    required    string    body    -
  --quantity
    required    integer    body    -
  --auto_placement
    optional    string    body    -
  --extend_param.charging_mode
    optional    string    body    -
  --extend_param.enterprise_project_id
    optional    string    body    -
  --extend_param.is_auto_pay
    optional    boolean    body    -
  --extend_param.is_auto_renew
    optional    boolean    body    -
  --extend_param.period_num
    optional    integer    body    -
  --extend_param.period_type
    optional    string    body    -
  --tags.[N].key
    optional    string    body    -
  --tags.[N].value
    optional    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DeH CreateDedicatedHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH CreateDedicatedHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_placement": "off",
    "availability_zone": "string",
    "extend_param": {
      "charging_mode": "string",
      "enterprise_project_id": "string",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "string"
    },
    "host_type": "string",
    "name": "string",
    "quantity": 0,
    "tags": [
      {
        "key": "string",
        "value": "string"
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
hcloud DeH CreateDedicatedHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    -
  order_id
    string    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "jobId": "ff80808294ede1ae0194ee0cfbe30004"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
