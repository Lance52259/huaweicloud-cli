# ShowImageCheckRuleDetail

This API is used to query the mirror configuration check report.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/image/baseline/check-rule/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    Region ID
  --check_name
    required    string    query    Baseline name
  --check_rule_id
    required    string    query    Check item ID
  --check_type
    required    string    query    **Definition**
    Baseline type. The values for **check_type** and **check_name** are the same for Linux servers. For example, they can both be set to **SSH** or **CentOS 7**. For Windows servers, the values for **check_type** and **check_name** are different. For example, **check_type** can be set to **Windows Server 2019 R2** or **Windows Server 2016 R2**.
    **Constraints**
    N/A
    **Range**
    The value of **check_type** can be obtained from the data returned by the API **/v5/{project_id}/baseline/risk-configs**.
    **Default Value**
    N/A
  --image_type
    required    string    query    Image type. The options are as follows:
      - private_image: private image repository
      - shared_image: shared image repository
      - local_image: local image
      - instance_image: enterprise image
  --standard
    required    string    query    Standard type. Its value can be:
      - cn_standard: DJCP MLPS compliance standard
      - hw_standard: Cloud security practice standard
  --enterprise_project_id
    optional    string    query    ID of the enterprise project that a server belongs.
    An enterprise project can be configured only after the enterprise project function is enabled.
    Enterprise project ID. The value **0** indicates the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you have only the permission on an enterprise project, you need to transfer the enterprise project ID to query the server in the enterprise project. Otherwise, an error is reported due to insufficient permission.
  --image_id
    optional    string    query    Image ID
  --image_name
    optional    string    query    Image name
  --image_version
    optional    string    query    Image tag name
  --instance_id
    optional    string    query    Enterprise repository instance ID. This API is not required for SWR shared edition.
  --namespace
    optional    string    query    Specifies the organization name. If no image information is available, all images are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowImageCheckRuleDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowImageCheckRuleDetail --skeleton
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
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "namespace": "value",
    "standard": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowImageCheckRuleDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  description
    string    Check item description
  reference
    string    Reference
  audit
    string    Audit description
  remediation
    string    Suggestion
  check_info_list.[N].check_description
    string    Test case description
  check_info_list.[N].current_value
    string    Current result
  check_info_list.[N].suggest_value
    string    Expected result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit": "Check the **/etc/pam.d/system** configuration file.",
  "check_info_list": [
    {
      "check_description": "Check the **/etc/pam.d/system-auth** configuration file.",
      "current_value": "",
      "suggest_value": "Configure **auth required** in each file."
    }
  ],
  "description": "The two options ClientAliveInterval and ClientAliveCountMax control the timeout of SSH sessions. The ClientAliveInterval parameter sets a timeout interval in seconds after which if no data has been received from the client, sshd will send a message through the encrypted channel to request a response from the client. The ClientAliveCountMax parameter sets the number of client alive messages which may be sent without sshd receiving any messages back from the client. For example, if the ClientAliveInterval is set to 15s and the ClientAliveCountMax is set to 3, unresponsive SSH clients will be disconnected after approximately 45s.",
  "reference": "",
  "remediation": "Edit the /etc/ssh/sshd_config file to set the parameter as follows:\nClientAliveInterval 300\nClientAliveCountMax 0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
