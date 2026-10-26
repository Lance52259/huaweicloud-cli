# CreateGroupRmsResourceRelation

Create group resource association.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/group-resource-relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cmdb_resource_id_list.[N]
    required    array<string>    body    cmdb resource id list
  --group_id
    required    string    body    cloudCMDB uuid
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateGroupRmsResourceRelation --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateGroupRmsResourceRelation --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cmdb_resource_id_list": [
      {}
    ],
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateGroupRmsResourceRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    cloudCMDB uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "687e0526705dd42025d328d8"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
