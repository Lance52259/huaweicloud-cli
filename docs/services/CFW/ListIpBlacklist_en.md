# ListIpBlacklist

Obtain the IP address blacklist imported to the firewall instance. For a standard edition firewall, only one EIP record is displayed. For a professional edition firewall, one or more EIP, NAT, or EIP and NAT records may be displayed, depending on the imported records.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ptf/ip-blacklist`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --limit
    required    integer    query    Number of records on each page. The value range is 1 to 1024.
  --offset
    required    integer    query    Offset of data query, which is used for pagination query. It specifies the start position of the query records. The value must be a number greater than or equal to 0.
```

## Examples

```bash
hcloud CFW ListIpBlacklist --cli-profile=profileName --project_id=value --fw_instance_id=value --limit=1 --offset=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    Number of records returned in a query. The value is assigned when the API is called.
  data.offset
    integer    Offset of the next query after the current query results are returned.
  data.records.[N].name
    string    Name of the IP address blacklist file, which is the same as the exported file name.
  data.records.[N].effect_scope.[N]
    array<integer>    Effective scope of the IP address blacklist. **1** indicates EIP, and **2** indicates NAT.
  data.records.[N].import_status
    integer    Import status of the IP address blacklist: **2** (generating), **1** (succeeded), or **0** (failed)
  data.records.[N].import_time
    integer    Import time of the IP address blacklist
  data.records.[N].error_message
    string    Error message displayed for an import failure.
  data.total
    integer    Total number of IP address blacklists under a firewall instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"Example of a successful query:\n{\n  \"data\": {\n    \"limit\": 50,\n    \"offset\": 0,\n    \"records\": [\n      {\n        \"name\": \"ip-blacklist-eip.txt\",\n        \"effect_scope\": [\n          1 ],\n        \"import_status\": 1,\n        \"import_time\": 1740995060000,\n        \"error_message\": \"time out\"\n      }\n    ],\n    \"total\": 1\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
