# ListProtectedVpcs

This API is used to query information about protected VPCs.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpcs/protection`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object_id
    required    string    query    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    If **type** is set to **0**, **object_id** is the ID of the protected object at the Internet border. If **type** is set to **1**, **object_id** is the ID of the protected object at the VPC border.  Here, a protected object ID whose **type** is **1** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID. The ID is the enterprise project ID planned based on organization conditions. You can obtain the enterprise project ID by referring to [How Do I Obtain an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**
    If no enterprise project is enabled, the value is 0.
    **Range**
    N/A
    **Default Value**
    N/A
  --fw_instance_id
    optional    string    query    **Definition**
    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ListProtectedVpcs --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    **Definition**
    Total number of protected VPCs.
    **Range**
    N/A
  data.self_total
    integer    **Definition**
    The firewall can protect VPCs across accounts. **self_total** indicates the total number of protected VPCs in the current project.
    **Range**
    N/A
  data.other_total
    integer    **Definition**
    The east-west firewall protection can protect VPCs across accounts. **other_total** indicates the number of protected VPCs in other projects.
    **Range**
    N/A
  data.protect_vpcs.[N].vpc_id
    string    **Definition**
    ID of a protected VPC added for east-west protection.
    **Range**
    N/A
  data.self_protect_vpcs.[N].vpc_id
    string    **Definition**
    ID of a protected VPC added for east-west protection.
    **Range**
    N/A
  data.other_protect_vpcs.[N].vpc_id
    string    **Definition**
    ID of a protected VPC added for east-west protection.
    **Range**
    N/A
  data.total_assets
    integer    **Definition**
    Total number of VPC assets of a tenant.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "other_protect_vpcs": [],
    "other_total": 0,
    "protect_vpcs": [],
    "self_protect_vpcs": [],
    "self_total": 0,
    "total": 0,
    "total_assets": 5
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00109004",
  "error_msg": "HTTP request error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
