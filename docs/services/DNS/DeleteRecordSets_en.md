# DeleteRecordSets

This API is used to delete a record set when it is no longer used.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE 02 /v2.1/zones/{{zone_id}}/recordsets/{{recordset_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --recordset_id
    required    string    path    **Definition**
    Record set ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --zone_id
    required    string    path    **Definition**
    Zone ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DNS DeleteRecordSets --cli-profile=profileName --recordset_id=value --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    **Definition**
    Record set ID
    **Range**
    N/A
  name
    string    **Definition**
    Record set name
    **Range**
    N/A
  description
    string    **Definition**
    The description of the record set.
    **Range**
    The value can contain a maximum of 255 characters.
  zone_id
    string    **Definition**
    Zone ID of the record set
    **Range**
    N/A
  zone_name
    string    **Definition**
    Zone name of the record set
    **Range**
    N/A
  type
    string    **Definition**
    Record set type
    **Range**
    N/A
  ttl
    integer    **Definition**
    Record set caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
    **Range**
    N/A
  records.[N]
    array<string>    **Definition**
    Record set value
    **Range**
    N/A
  created_at
    string    **Definition**
    The time when the record set was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  updated_at
    string    **Definition**
    The time when the record set was last modified.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  status
    string    **Definition**
    The status of the record set.
    **Range**
    - **ACTIVE**: The zone is normal.
    - **PENDING_CREATE**: The zone is being created.
    - **PENDING_UPDATE**: The zone is being updated.
    - **PENDING_DELETE**: The zone is being deleted.
    - **PENDING_FREEZE**: The zone is being frozen.
    - **FREEZE**: The zone is frozen.
    - **ILLEGAL**: The zone is frozen due to abuse.
    - **POLICE**: The zone is frozen due to security reasons.
    - **PENDING_DISABLE**: The zone is being disabled.
    - **DISABLE**: The zone is disabled.
    - **ERROR**: The zone failed to be created.
  default
    boolean    **Definition**
    Whether the record set is created by default. A default record set cannot be deleted.
    **Range**
    N/A
  project_id
    string    **Definition**
    ID of the project to which the record set belongs
    **Range**
    N/A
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
  line
    string    **Definition**
    Resolution line ID
    **Range**
    N/A
  weight
    integer    **Definition**
    Weight of the record set
    **Range**
    **0** to **1000**
  health_check_id
    string    **Definition**
    Health check ID
    **Range**
    N/A
  alias_target.resource_type
    string    **Definition**
    Services that support domain name aliases
    **Constraints**
    N/A
    **Range**
    - **cloudsite**: Enterprise Web Portal (EWP)
    - **waf**: Web Application Firewall (WAF)
    
    **Default Value**
    N/A
  alias_target.resource_domain_name
    string    **Definition**
    Domain name of the target service
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "alias_target": null,
  "created_at": "2016-11-17T12:03:17.827",
  "default": false,
  "description": "This is an example record set.",
  "health_check_id": null,
  "id": "2c9eb155587228570158722b6ac30007",
  "line": "default_view",
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30007"
  },
  "name": "www.example.com.",
  "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
  "status": "PENDING_DELETE",
  "ttl": 300,
  "type": "A",
  "updated_at": "2016-11-17T12:56:06.439",
  "weight": 1,
  "zone_id": "2c9eb155587194ec01587224c9f90149",
  "zone_name": "example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
