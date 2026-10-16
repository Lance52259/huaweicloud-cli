# ListAccounts

This API is used to query the account list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/system/multi-account/accounts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    0 - 1024
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CFW ListAccounts --cli-profile=profileName --project_id=value --fw_instance_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Quantity limit.
    **Range**
    N/A
  data.offset
    integer    **Definition**
    Offset.
    **Range**
    N/A
  data.records.[N].account_id
    string    **Definition**
    Account ID.
    **Range**
    N/A
  data.records.[N].account_name
    string    **Definition**
    Account name.
    **Range**
    N/A
  data.records.[N].eip_count_protected
    integer    **Definition**
    Number of protected EIPs.
    **Range**
    N/A
  data.records.[N].eip_count_total
    integer    **Definition**
    Total EIPs.
    **Range**
    N/A
  data.records.[N].eip_count_unprotected
    integer    **Definition**
    Number of unprotected EIPs.
    **Range**
    N/A
  data.records.[N].organization_id
    string    **Definition**
    Organization ID.
    **Range**
    N/A
  data.records.[N].project_id
    string    **Definition**
    Project ID.
    **Range**
    N/A
  data.records.[N].project_name
    string    **Definition**
    Project name.
    **Range**
    N/A
  data.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "account_id": "09bb24e6f280d23d0f9fc0104b901480",
        "account_name": "SCC_CNFW_c00617156",
        "eip_count_protected": 0,
        "eip_count_total": 36,
        "eip_count_unprotected": 36,
        "organization_id": "o-r0b4bh2jcr1ke7yn70uhwlp5d0ktwisb",
        "project_id": "09bb24e6fe80d23d2fa2c010b53b418c",
        "project_name": "cn-north-7"
      }
    ],
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
