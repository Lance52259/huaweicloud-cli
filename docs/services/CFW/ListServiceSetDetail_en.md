# ListServiceSetDetail

This API is used to query details about a service group.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service-sets/{{set_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --set_id
    required    string    path    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --query_service_set_type
    optional    integer    query    Type of the service group to be queried: **0** (user-defined service group), **1** (predefined service group).
```

## Examples

1. Run `hcloud CFW ListServiceSetDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListServiceSetDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "set_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "query_service_set_type": 1
  }
}
```

```bash
hcloud CFW ListServiceSetDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Service group ID.
  data.name
    string    Service group name.
  data.description
    string    Service group description.
  data.service_set_type
    integer    Service group type: **0** (user-defined service group), **1** (common web service), **2** (common remote login and ping), or **3** (common database).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "221cfdca-3abf-4c30-ab0d-516a03c70866",
    "name": "ceshi2",
    "service_set_type": 0
  }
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
