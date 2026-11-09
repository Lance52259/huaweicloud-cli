# ShowV2Agency

Query authorization to AI DataLake service agency. Users call this API to query the agency authorized to AI DataLake, and the specific permission content in the agency. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `GET /v2/agencies/{{agency_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_name
    required    string    path    **Parameter Description**: Agency name.
    **Constraints**: Fixed value ai_datalake_admin_trust。
    **Value Range**: N/A.
    **Default Value**: N/A.
```

## Examples

```bash
hcloud AIDataLake ShowV2Agency --cli-profile=profileName --agency_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agency_name
    string    **Parameter Description**: Agency name.
    **Value Range**: Fixed value ai_datalake_admin_trust。
  authorized
    boolean    **Parameter Description**: Whether authorized. If the user's service agency permissions include the required agency permissions, returns true, otherwise returns false.
    **Value Range**: 
      - true: Authorized.
      - false: Not authorized.
  create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  agency_policies.[N].policy_name
    string    **Parameter Description**: Permission policy name, specifying the authorization to AI DataLake service permission policies.
    **Value Range**: 
      - AI_DATALAKE_COMMON_POLICY: Basic service related permission policy.
      - AI_DATALAKE_SELF_POLICY: Service self-access permission policy, used for internal service resource access.
      - AI_DATALAKE_SMN_POLICY: Permission policy related to message notification functions, used to forward system notification messages to SMN.
      - AI_DATALAKE_LAKEFORMATION_POLICY: Permission policy related to LakeFormation functions.
      - AI_DATALAKE_AOM_POLICY: Permission policy related to AOM functions.
      - AI_DATALAKE_SWR_POLICY: Permission policy related to image package registration functions.
      - AI_DATALAKE_LTS_POLICY: Permission policy related to logging functions.
      - AI_DATALAKE_VPCEP_POLICY: Permission policy related to network connectivity functions.
      - AI_DATALAKE_DNS_POLICY: Permission policy related to DNS.
      - AI_DATALAKE_OBS_POLICY: Permission policy related to OBS.
      - AI_DATALAKE_VPC_POLICY: Permission policy related to VPC.
      - AI_DATALAKE_DCS_POLICY: Permission policy related to DCS.
      - AI_DATALAKE_DEW_POLICY: Permission policy related to DEW.
  agency_policies.[N].display_name
    string    **Parameter Description**: Permission policy name.
    **Value Range**: Length 0-128 characters.
  agency_policies.[N].is_required
    boolean    **Parameter Description**: Whether required.
    **Value Range**: 
      - true: Required.
      - false: Not required.
  agency_policies.[N].is_enable
    boolean    **Parameter Description**: Whether enabled. As long as authorized (policy exists and effect is Allow), it is true。
    **Value Range**: 
      - true: Enabled.
      - false: Not enabled.
  agency_policies.[N].description
    string    **Parameter Description**: Policy description.
    **Value Range**: Length is0~128characters.
  agency_policies.[N].action_details.[N].action
    string    **Parameter Description**: Permission operation content.
    **Value Range**: Length 0-128 characters.
  agency_policies.[N].action_details.[N].action_description
    string    **Parameter Description**: Permission operation description, explaining the specific meaning of the operation.
    **Value Range**: Length 0-1024 characters.
  agency_policies.[N].create_time
    string    **Parameter Description**: Resource creation time.
    **Value Range**: ISO 8601 format, yyyy-MM-dd'T'HH:mm:ss.SSSZ, UTC time.
  agency_policies.[N].changed_action_details.[N].action
    string    **Parameter Description**: Permission operation content.
    **Value Range**: Length 0-256 characters.
  agency_policies.[N].changed_action_details.[N].action_description
    string    **Parameter Description**: Permission operation description information.
  agency_policies.[N].changed_action_details.[N].change_type
    string    **Parameter Description**: Change type. Added indicates permission operations that need to be added.
    **Value Range**: 
      - added: Need to add
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "ai_datalake_admin_trust",
  "agency_policies": [
    {
      "action_details": [
        {
          "action": "lakeformation:instance:show",
          "action_description": "View instance details"
        }
      ],
      "changed_action_details": [
        {
          "action": "iam:agencies:deleteAgency",
          "action_description": "Delete agency",
          "change_type": "added"
        }
      ],
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "description": "Using AI DataLake requires obtaining some necessary permissions.",
      "display_name": "AI DataLake basic permissions",
      "is_enable": true,
      "is_required": false,
      "policy_name": "AI_DATALAKE_COMMON_POLICY"
    }
  ],
  "authorized": true,
  "create_time": "2025-01-10T03:37:12.000+00:00"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Enter correct resource and project IDs."
}
```
### Error response example (HTTP 408)

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
