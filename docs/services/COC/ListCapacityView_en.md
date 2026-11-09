# ListCapacityView

Querying Application Capacity Data.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/capacity`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    optional    string    body    the user selects the ID value corresponding to the current application.
  --component_id
    optional    string    body    the user selects the ID value corresponding to the current component.
  --domain_id
    optional    string    body    the user logs in with the account ID corresponding to the tenant, which is the tenant ID
  --group_id
    optional    string    body    the user selects the ID value corresponding to the current group.
  --provider_obj.[N].provider
    optional    string    body    cloud service name
  --provider_obj.[N].type
    optional    string    body    resource type name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListCapacityView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListCapacityView --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_id": "6780dec23f1b240bc0295d11",
    "component_id": "6823fb1d2717d06da8804777",
    "domain_id": "string",
    "group_id": "6823fb3a2717d06da880477f",
    "provider_obj": [
      {
        "provider": "ecs",
        "type": "cloudservers"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListCapacityView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].sum_size
    string    total hard drive capacity
  data.[N].sum_cpu
    string    Total number of allocated CPUs
  data.[N].sum_mem
    string    total memory allocation volume
  data.[N].provider
    string    cloud service types
  data.[N].type
    string    cloud service resource types
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "provider": "ecs",
      "sum_cpu": "17",
      "sum_mem": "39936",
      "type": "cloudservers"
    },
    {
      "provider": "bms",
      "sum_cpu": "0",
      "sum_mem": "0",
      "type": "servers"
    },
    {
      "provider": "evs",
      "sum_size": "1670",
      "type": "volumes"
    },
    {
      "provider": "rds",
      "sum_cpu": "16",
      "sum_mem": "32",
      "sum_size": "370",
      "type": "instances"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
