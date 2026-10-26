# ListCapacityOrder

Query the ranking of application, component, and group capacity data.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/capacity/order`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider
    required    string    query    cloud rervice Name
  --type
    required    string    query    resource type name.
  --application_id
    optional    string    query    application id.
  --component_id
    optional    string    query    component id.
  --group_id
    optional    string    query    group id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListCapacityOrder --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListCapacityOrder --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "application_id": "value",
    "component_id": "value",
    "group_id": "value",
    "provider": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListCapacityOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].type
    string    types of capacity
  data.[N].rank_list.id
    string    application or component or group id
  data.[N].rank_list.name
    string    name of the application, component, or group
  data.[N].rank_list.value
    string    capacity value of an application, component, or group
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "rank_list": [
        {
          "id": "67dccc6bcc8db1018650ce26",
          "name": "test_cmdb_intelligent_association",
          "value": "1187.0"
        },
        {
          "id": "6784d2cf796f946ff344708a",
          "name": "vvvvvvvvvv",
          "value": "1075.0"
        },
        {
          "id": "6788bdadbc066c540614692a",
          "name": "dddddddd",
          "value": "525.0"
        },
        {
          "id": "67dccc20cc8db10186500689",
          "name": "cadacca",
          "value": "4.0"
        },
        {
          "id": "687204a28e3d61245b9d54fb",
          "name": "group071201",
          "value": "1.0"
        }
      ],
      "type": "cpu"
    },
    {
      "rank_list": [
        {
          "id": "67dccc6bcc8db1018650ce26",
          "name": "test_cmdb_intelligent_association",
          "value": "2914304.0"
        },
        {
          "id": "6784d2cf796f946ff344708a",
          "name": "vvvvvvvvvv",
          "value": "2335744.0"
        },
        {
          "id": "6788bdadbc066c540614692a",
          "name": "dddddddd",
          "value": "1069056.0"
        },
        {
          "id": "67dccc20cc8db10186500689",
          "name": "cadacca",
          "value": "16384.0"
        },
        {
          "id": "687204a28e3d61245b9d54fb",
          "name": "group071201",
          "value": "1024.0"
        }
      ],
      "type": "mem"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
