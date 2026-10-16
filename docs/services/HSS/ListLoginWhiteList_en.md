# ListLoginWhiteList

This API is used to query the login whitelist.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/event/white-list/login`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --login_ip
    optional    string    query    Login source IP address
  --login_user_name
    optional    string    query    Login username
  --private_ip
    optional    string    query    **Definition**
    Server private IP address.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ListLoginWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListLoginWhiteList --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "login_ip": "value",
    "login_user_name": "value",
    "offset": 1,
    "private_ip": "value"
  }
}
```

```bash
hcloud HSS ListLoginWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].private_ip
    string    **Definition**
    Server private IP address.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].login_ip
    string    **Definition**
    Login source IP address.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].login_user_name
    string    **Definition**
    Login username.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].update_time
    integer    Update time, in milliseconds
  data_list.[N].remarks
    string    Remarks
  data_list.[N].enterprise_project_name
    string    Enterprise project name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "enterprise_project_name": "All projects",
      "login_ip": "10.112.30.241",
      "login_user_name": "root",
      "private_ip": "10.112.30.241",
      "update_time": 1730880418578
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
