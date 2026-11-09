# AddServiceItems

This API is used to add service group members in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service-items`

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
  --service_items.[N].dest_port
    required    string    body    Destination port.
  --service_items.[N].protocol
    required    integer    body    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  --service_items.[N].source_port
    required    string    body    Source port.
  --set_id
    required    string    body    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --service_items.[N].description
    optional    string    body    Service member description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddServiceItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddServiceItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "service_items": [
      {
        "description": "this is a service item",
        "dest_port": "22",
        "protocol": 0,
        "source_port": "80"
      }
    ],
    "set_id": "789b00b6-9013-4245-9c41-6227e60f8a3f"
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
hcloud CFW AddServiceItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.items.[N].id
    string    Service group member ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "items": [
      {
        "id": "cc41c4af-86e8-4ed2-80ad-87d399aeaed0"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200001",
  "error_msg": "Empty parameter."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
