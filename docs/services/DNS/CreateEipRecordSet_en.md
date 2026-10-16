# CreateEipRecordSet

This API is used to create a PTR record for an EIP.

- Service: DNS (DNS)
- API Version: v2
- Request: `PATCH 01 /v2/reverse/floatingips/{{region}}:{{floatingip_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --floatingip_id
    required    string    path    EIP ID.
  --region
    required    string    path    Region of the tenant.
  --ptrdname
    required    string    body    The zone of the PTR record
  --description
    optional    string    body    Descriptions about the PTR record
  --enterprise_project_id
    optional    string    body    ID of the enterprise project associated with the PTR record. The value contains a maximum of 36 characters. The default value is **0**.
  --tags.[N].key
    optional    string    body    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --tags.[N].value
    optional    string    body    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  --ttl
    optional    integer    body    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied. The value ranges from **1** to **2147483647**.
```

## Examples

1. Run `hcloud DNS CreateEipRecordSet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateEipRecordSet --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "ptrdname": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl": 1
  },
  "path": {
    "floatingip_id": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS CreateEipRecordSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    PTR record ID, which is in {region}:{floatingip_id} format
  ptrdname
    string    The zone of the PTR record
  description
    string    Descriptions about the PTR record
  ttl
    integer    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
  address
    string    EIP address.
  status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - ERROR: Failed
  action
    string    **Definition**
    Requested operation on the resource.
    **Range**
    - CREATE: Create
    - UPDATE: Update
    - DELETE: Delete
    - NONE: No operation
  links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  enterprise_project_id
    string    ID of the enterprise project associated with the PTR record. The value contains a maximum of 36 characters.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "action": "CREATE",
  "address": "10.154.52.138",
  "description": "Description for this PTR record",
  "enterprise_project_id": 0,
  "id": "region_id:c5504932-bf23-4171-b655-b87a6bc59334",
  "links": {
    "self": "https://Endpoint/v2/reverse/floatingips/region_id:c5504932-bf23-4171-b655-b87a6bc59334"
  },
  "ptrdname": "www.example.com.",
  "status": "PENDING_CREATE",
  "ttl": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
