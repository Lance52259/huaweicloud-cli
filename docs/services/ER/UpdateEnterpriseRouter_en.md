# UpdateEnterpriseRouter

This API is used to update basic information about the enterprise router.

- Service: ER (ER)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/enterprise-router/instances/{{er_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --instance.auto_accept_shared_attachments
    optional    boolean    body    Whether to automatically accept shared attachments. The default value is false, indicating that the function is disabled.
  --instance.default_association_route_table_id
    optional    string    body    Default association route table ID
  --instance.default_propagation_route_table_id
    optional    string    body    Default propagation route table ID
  --instance.description
    optional    string    body    Supplementary information about an enterprise router
  --instance.enable_default_association
    optional    boolean    body    Whether to enable Default Route Table Association.
  --instance.enable_default_propagation
    optional    boolean    body    Whether to enable Default Route Table Propagation.
  --instance.name
    optional    string    body    Enterprise router name
```

## Examples

1. Run `hcloud ER UpdateEnterpriseRouter --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER UpdateEnterpriseRouter --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance": {
      "auto_accept_shared_attachments": true,
      "default_association_route_table_id": "value",
      "default_propagation_route_table_id": "value",
      "description": "value",
      "enable_default_association": true,
      "enable_default_propagation": true,
      "name": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ER UpdateEnterpriseRouter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": {
    "asn": 64512,
    "auto_accept_shared_attachments": false,
    "availability_zone_ids": [
      "az1"
    ],
    "created_at": "2019-09-06 02:11:13Z",
    "default_association_route_table_id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "default_propagation_route_table_id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "description": "this is my first enterprise router",
    "enable_default_association": true,
    "enable_default_propagation": true,
    "id": "94c2b814-99dc-939a-e811-ae84c61ea3ff",
    "name": "my_er",
    "project_id": "08d5a9564a704afda6039ae2babbef3c",
    "state": "pending",
    "updated_at": "2019-09-06 02:11:13Z"
  },
  "request_id": "14c2b814-99dc-939b-e81c-ae84c61ea3f7"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
