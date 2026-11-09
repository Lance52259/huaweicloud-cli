# UpdateScript

Modifying Job Scripts: Custom Scripts.
Constraints:
Script Name: The script name under the same tenant must be unique. It contains a maximum of 64 characters, including letters, digits, and underscores (_).
The script content can contain a maximum of 4096 characters.
A maximum of 20 script parameters are supported.
Script Description: Enter a maximum of 256 characters.
The name of a single parameter contains 64 characters, including only letters, digits, and underscores (_).
The value of a single parameter can contain a maximum of 1024 characters. The regular expression is ^((?!.{2,})[a-zA-Z0-9_-/.*\x20?:",=+@\[{]}])*$.
If the modified script has a reviewer, you need to select reviewers again after the modification.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/job/scripts/{{script_uuid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --script_uuid
    required    string    path    Script UUID.
  --content
    required    string    body    Script Content
  --description
    required    string    body    Description
  --properties.protocol
    optional    string    body    Approval message notification agreement, which is used to notify approvers
    DEFAULT: default value
    SMS: SMS
    Email: email
    DING_TALK: DingTalk
    WE_LINK:welink
    WECHAT: WeChat
    CALLNOTIFY: language
    NOT_TO_NOTIFY: not notify
  --properties.reviewers.[N].reviewer_id
    optional    string    body    Reviewer ID (IAM user ID)
  --properties.reviewers.[N].reviewer_name
    optional    string    body    Reviewer name (IAM username)
  --properties.risk_level
    optional    string    body    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  --properties.version
    optional    string    body    Script version number
  --script_params.[N].param_description
    optional    string    body    Description
  --script_params.[N].param_name
    optional    string    body    The parameter name can contain only letters, digits, and underscores (_).
  --script_params.[N].param_order
    optional    integer    body    This parameter is deprecated and does not take effect.
  --script_params.[N].param_value
    optional    string    body    1.The parameter length ranges from 1 to 4096 characters.
    2.The value can contain uppercase letters, lowercase letters, digits, and special characters (_-/.* ?:", =+@#\[{]}).
    3.Continuous '.' is not allowed.
  --script_params.[N].sensitive
    optional    boolean    body    Whether a parameter is sensitive.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "echo ${value}",
    "description": "Description when the script is modified.",
    "properties": {
      "protocol": "WECHAT",
      "reviewers": [
        {
          "reviewer_id": "e99a6f27cfe7497084ac9c07bfa573d7",
          "reviewer_name": "test"
        }
      ],
      "risk_level": "LOW",
      "version": "v1.0.0"
    },
    "script_params": [
      {
        "param_description": "Test parameters",
        "param_name": "value",
        "param_order": 0,
        "param_value": "test",
        "sensitive": false
      }
    ]
  },
  "path": {
    "script_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    script_uuid of the modified script
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SC2023110211155901a787af4"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "COC.00040701",
  "error_msg": "error_msg"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
