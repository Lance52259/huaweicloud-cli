# UpdateGrant

Update Grants

- Service: CSMS (CSMS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/csms/grants`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    query    Resource id
  --grantee_target_id
    required    string    body    Grantee target id
  --grantee_type
    required    string    body    Grantee type(0:USER; 2:GROUP)
  --resource_id
    required    string    body    Resource id
  --type
    required    string    body    Resource type(SECRET, GROUP)
  --validity_time
    optional    string    body    Validity time
```

## Examples

1. Run `hcloud CSMS UpdateGrant --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSMS UpdateGrant --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "grantee_target_id": "value",
    "grantee_type": "value",
    "resource_id": "value",
    "type": "value",
    "validity_time": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "resource_id": "value"
  }
}
```

```bash
hcloud CSMS UpdateGrant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.uuid
    string    Grant id, which exists when resource is granted to an individual
  data.resourceId
    string    Resource id
  data.type
    string    Grantee type(SECRET, GROUP)
  data.granteeUser
    string    Grantee user id
  data.createTime
    integer    Creation time
  data.updateTime
    integer    Update time
  data.validityTime
    integer    Validate date
  data.state
    integer    Status
  data.signature
    string    Signature
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "createTime": "2022-11-09 16:37:24",
    "granteeUser": "user_01",
    "resourceId": "43d643d2-95ec-4b0f-8020-a84f3ce931cc",
    "signature": "",
    "state": 0,
    "type": "SECRET",
    "updateTime": "2022-11-09 16:37:24",
    "uuid": "1c087a48-0d48-4222-9d34-ae43d30b27d2",
    "validityTime": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
