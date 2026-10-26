# ShowCheckRuleDetail

This API is used to query the report of a check item in a security configuration check.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/baseline/check-rule/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --check_name
    required    string    query    **Definition**
    Configuration check baseline name, for example, SSH, CentOS 7, or Windows.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 255 characters.
    **Default Value**
    N/A
  --check_rule_id
    required    string    query    **Definition**
    Check item ID, which can be obtained from the return data of the API **/v5/{project_id}/baseline/risk-config/{check_name}/check-rules**.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 255 characters.
    **Default Value**
    N/A
  --check_type
    required    string    query    **Definition**
    Baseline type. For Linux servers, the values for **check_type** and **check_name** are generally the same. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**. The value of **check_type** can be obtained from the data returned by the API **/v5/{project_id}/baseline/risk-configs**.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 255 characters.
    **Default Value**
    N/A
  --standard
    required    string    query    **Definition**
    Standard type.
    **Constraints**
    N/A
    **Range**
    - **cn_standard**: DJCP MLPS compliance standard
    - **hw_standard**: Cloud security practice standard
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
  --host_id
    optional    string    query    **Definition**
    Server ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 0 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowCheckRuleDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowCheckRuleDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_id": "value",
    "check_type": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowCheckRuleDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    **Definition**
    Description of the current check item (check rule).
    **Range**
    N/A
  reference
    string    **Definition**
    Basis for the check item (rule) setting.
    **Range**
    N/A
  audit
    string    **Definition**
    Audit description of the check item (rule).
    **Range**
    N/A
  remediation
    string    **Definition**
    Modification suggestions for the check item (rule).
    **Range**
    N/A
  check_info_list.[N].check_description
    string    **Definition**
    Test case description.
    **Range**
    N/A
  check_info_list.[N].current_value
    string    **Definition**
    Current scenario.
    **Range**
    N/A
  check_info_list.[N].suggest_value
    string    **Definition**
    Expected result.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit": "Run the following commands and verify that ClientAliveInterval is smaller than 300 and ClientAliveCountMax is 3 or less:\n#grep '^ClientAliveInterval' /etc/ssh/sshd_config\nClientAliveInterval 300(default is 0)\n#grep '^ClientAliveCountMax' /etc/ssh/sshd_config\nClientAliveCountMax 0(default is 3)",
  "check_info_list": [
    {
      "check_description": "description"
    },
    {
      "current_value": "current_value"
    },
    {
      "suggest_value": "suggest_value"
    }
  ],
  "description": "The two options ClientAliveInterval and ClientAliveCountMax control the timeout of SSH sessions. The ClientAliveInterval parameter sets a timeout interval in seconds after which if no data has been received from the client, sshd will send a message through the encrypted channel to request a response from the client. The ClientAliveCountMax parameter sets the number of client alive messages which may be sent without sshd receiving any messages back from the client. For example, if the ClientAliveInterval is set to 15s and the ClientAliveCountMax is set to 3, unresponsive SSH clients will be disconnected after approximately 45s.",
  "reference": "",
  "remediation": "Edit the /etc/ssh/sshd_config file to set the parameter as follows:\nClientAliveInterval 300\nClientAliveCountMax 0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
