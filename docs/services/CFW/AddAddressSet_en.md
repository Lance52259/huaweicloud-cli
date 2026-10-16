# AddAddressSet

This API is used to add an address group.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/address-set`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --name
    required    string    body    IP address group name.
  --object_id
    required    string    body    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects). Here, only the protected object ID of the **type** with the value **0** can be used.
  --address_type
    optional    integer    body    Address type: **0** (IPv4), **1** (IPv6).
  --description
    optional    string    body    Address group description.
```

## Examples

1. Run `hcloud CFW AddAddressSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddAddressSet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "address_type": 1,
    "description": "value",
    "name": "value",
    "object_id": "value"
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

```bash
hcloud CFW AddAddressSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Address group ID.
  data.name
    string    IP address group name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "9dffcd62-23bf-4456-83fa-80fa0fee47db",
    "name": "name"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00900020",
  "error_msg": "The number of address groups exceeds the upper limit."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
