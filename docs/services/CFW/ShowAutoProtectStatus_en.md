# ShowAutoProtectStatus

This API is used to obtain the automatic EIP protection status.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eip/auto-protect-status/{{object_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object_id
    required    string    path    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
```

## Examples

```bash
hcloud CFW ShowAutoProtectStatus --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.available_eip_count
    integer    Number of EIPs that can be protected.
  data.beyond_max_count
    boolean    Whether the number of EIPs exceeds the upper limit.
  data.eip_protected_self
    integer    Number of protected EIPs.
  data.eip_total
    integer    Total EIPs.
  data.eip_un_protected
    integer    Number of unprotected EIPs.
  data.object_id
    string    Protected object ID.
  data.status
    integer    Whether to enable automatic protection for new EIPs: **1** (yes), **0** (no).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "available_eip_count": 50,
    "beyond_max_count": false,
    "eip_protected_self": 15,
    "eip_total": 24,
    "eip_un_protected": 9,
    "object_id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e",
    "status": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
