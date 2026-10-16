# ListAttackActionTypes

This API is used to query the number of events by protective actions.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/overviews/attack/action-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --from
    required    integer    query    **Definition**
    Start time (timestamp in milliseconds). This parameter must be used together with **to**.
    **Constraints**
    from <= to
    **Range**
    The maximum range from **from** to **to** is 30 days.
    **Default Value**
    N/A
  --to
    required    integer    query    **Definition**
    End time (timestamp in milliseconds). This parameter must be used together with **from**.
    **Constraints**
    The maximum range from **from** to **to** is 30 days.
    **Range**
    The end time cannot be later than the end time of the current day.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    You can query the enterprise project ID by calling the ListEnterpriseProject interface of the Enterprise Project Management Service (EPS). If you need to query the resource information bound to all enterprise projects of the current user, please pass the parameter all_granted_eps.
    **Constraints:**
    Not applicable
    **Range:**
    - 0: Represents the default enterprise project
    - all_granted_eps: Represents all enterprise projects
    - Other enterprise project IDs: Length of 36 characters
    **Default Value:**
    0
```

## Examples

```bash
hcloud WAF ListAttackActionTypes --cli-profile=profileName --project_id=value --from=1 --to=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of **AttackActionCountItem**.
  items.[N].key
    string    **Definition**
    Protective action.
    **Range**
    - **block**: WAF blocks requests that trigger the rate limit set in the rule.
    - **log**: WAF logs requests that trigger the rate limit set in the rule but does not block them.
    - **captcha**: If the request exceeds the rate limit you configure, a verification code is displayed for human-machine verification. The request will not be allowed unless the verification is successful. Currently, verification code supports English.
    - **dynamic_block**: Requests that trigger the rule are blocked based on the allowable frequency you configure after the first rate limit period is over.
    - **advanced_captcha**: If your website visitor triggers the rate limit you set, CAPTCHA verification is required.
  items.[N].num
    integer    **Definition**
    Quantity.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "key": "block",
      "num": 5
    },
    {
      "key": "log",
      "num": 3
    }
  ],
  "total": 2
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
