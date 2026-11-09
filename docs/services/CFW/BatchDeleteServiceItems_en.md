# BatchDeleteServiceItems

This API is used to delete service group members in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/service-items`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --service_item_ids.[N]
    required    array<string>    body    List of service group member IDs. Service group member IDs can be obtained by calling the [API for querying the service group member list](ListServiceItems.xml). Find the value in **data.records.item_id** (The period [.] is used to separate different levels of objects).
  --set_id
    required    string    body    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchDeleteServiceItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchDeleteServiceItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "service_item_ids": [
      {}
    ],
    "set_id": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW BatchDeleteServiceItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    ID list of the service group members to be deleted in batches.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    "f837f7ae-22c9-449d-a99c-4be24533e243"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "Object not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
