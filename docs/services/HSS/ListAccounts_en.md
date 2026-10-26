# ListAccounts

This API is used to query the multi-account list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/setting/account/accounts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**
    Specifies the security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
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
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListAccounts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListAccounts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListAccounts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].account_name
    string    **Definition**
    Unique name of an account, which is used to identify the account.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_). It cannot start or end with a special character.
  data_list.[N].account_id
    string    **Definition**
    Unique ID of an account, which uniquely identifies an account.
    **Range**
    The value is a string of 1 to 64 characters and complies with the naming rules of the platform account ID (for example, UUID or numbers).
  data_list.[N].organization_id
    string    **Definition**
    Unique ID of the organization that the account belongs to.
    **Range**
    The value is a string of 1 to 64 characters and must comply with the naming rule of the platform organization ID.
  data_list.[N].project_id
    string    **Definition**
    Unique ID of the project that the account belongs to.
    **Range**
    The value is a string of 1 to 64 characters and must comply with the naming rule of the platform project ID.
  data_list.[N].project_name
    string    **Definition**
    Name of the project that the account belongs to, which is used to identify the project.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_). There is no complexity requirement.
  data_list.[N].host_num
    integer    **Definition**
    Total number of servers associated with the current account.
    **Range**
    Non-negative integer. The minimum value is 0 and the maximum value depends on the platform resource quota.
  data_list.[N].vulnerability_num
    integer    **Definition**
    Total number of vulnerabilities on the servers under the current account.
    **Range**
    The value is a non-negative integer ranging from 0 to 2,147,483,647.
  data_list.[N].baseline_num
    integer    **Definition**
    Total number of risks that failed the server baseline check under the current account.
    **Range**
    The value is a non-negative integer ranging from 0 to 2,147,483,647.
  data_list.[N].intrusion_num
    integer    **Definition**
    Total number of security intrusion alarms on the servers under the current account.
    **Range**
    The value is a non-negative integer ranging from 0 to 2,147,483,647.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "account_id": "6a321faa6e6c4a18b5bf19dd954377b5",
      "account_name": "scc_cnfw",
      "baseline_num": 77,
      "host_num": 11,
      "intrusion_num": 0,
      "organization_id": "o-jbg8sokerqszi0zdo6vvaulwdsenonxz",
      "project_id": "2349ba469daf4b7daf268bb0261d18b0",
      "project_name": "cn-north-7",
      "vulnerability_num": 0
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
