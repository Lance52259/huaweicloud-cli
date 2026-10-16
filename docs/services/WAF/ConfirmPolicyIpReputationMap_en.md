# ConfirmPolicyIpReputationMap

This API is used to query details about threat intelligence control protection options.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/tag/ip-reputation/map`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**
    Type of the protection option. Currently, only **idc** is supported.
    **Constraints**
    N/A
    **Range**
    - idc
    **Default Value**
    N/A
  --lang
    optional    string    query    **Definition**
    Language
    **Constraints**
    N/A
    **Range**
    - **cn**: Chinese
    - **en**: English
    **Default Value**
    cn
```

## Examples

```bash
hcloud WAF ConfirmPolicyIpReputationMap --cli-profile=profileName --project_id=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ip_reputation_map.idc.[N]
    array<string>    **Definition**
    Types of content controlled by threat intelligence
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.Dr.Peng
    string    **Definition**
    Dr. Peng is a company that provides Internet data centers and cloud computing services.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.Google
    string    **Definition**
    Google, a globally renowned technology company, mainly provides search engine and cloud computing services.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.Tencent
    string    **Definition**
    Tencent, a well-known Internet enterprise in China, mainly provides social networking, games, and finance services.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.MeiTuan
    string    **Definition**
    Meituan, a leading life service e-commerce platform in China.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.Microsoft
    string    **Definition**
    Microsoft, a world-renowned technology company, provides services such as operating systems and office software.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.AliCloud
    string    **Definition**
    Alibaba Cloud, a cloud computing brand of Alibaba Group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.Amazon
    string    **Definition**
    Amazon, a globally renowned e-commerce and cloud computing company.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.VNET
    string    **Definition**
    21Vianet, a leading telecom-neutral Internet infrastructure service provider in China.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.HW
    string    **Definition**
    Huawei, a world-renowned communications technology company.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_reputation_map": {
    "idc": [
      "Dr.Peng",
      "Google",
      "Tencent",
      "MeiTuan",
      "AliCloud",
      "Microsoft",
      "Amazon",
      "HW",
      "VNET"
    ]
  },
  "locale": {
    "AliCloud": "Alibaba Cloud",
    "Amazon": "Amazon",
    "Dr.Peng": "Dr. Peng",
    "Google": "Google",
    "HW": "Huawei",
    "MeiTuan": "Meituan",
    "Microsoft": "Microsoft",
    "Tencent": "Tencent",
    "VNET": "VNET"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
