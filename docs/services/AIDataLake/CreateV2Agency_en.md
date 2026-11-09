# CreateV2Agency

Create Agency, authorizing specified permission policies to AI DataLake service. Users can selectively grant corresponding permissions by passing supported agency permission policies. This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/agencies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_names.[N]
    required    array<string>    body    **Parameter Description**: Permission policy list, specifying the policies to be authorized to AI DataLake service permission policies.
    **Constraints**: When creating an agency, must contain AI_DATALAKE_COMMON_POLICY、AI_DATALAKE_SELF_POLICY、AI_DATALAKE_LAKEFORMATION_POLICY、AI_DATALAKE_LTS_POLICY four required policies.
    **Value Range**: 
      - AI_DATALAKE_COMMON_POLICY: Basic service permission policy.
      - AI_DATALAKE_SELF_POLICY: AIDataLake service self-access permission policy, used for internal service resource access.
      - AI_DATALAKE_LAKEFORMATION_POLICY: Permission policy related to LakeFormation functions.
      - AI_DATALAKE_LTS_POLICY: Permission policy related to logging functions.
      - AI_DATALAKE_SMN_POLICY: Permission policy related to message notification functions, used to forward system notification messages to SMN.
      - AI_DATALAKE_AOM_POLICY: Permission policy related to AOM functions.
      - AI_DATALAKE_SWR_POLICY: Permission policy related to image package registration functions.
      - AI_DATALAKE_VPCEP_POLICY: Permission policy related to network connectivity functions.
      - AI_DATALAKE_DNS_POLICY: Permission policy related to DNS.
      - AI_DATALAKE_OBS_POLICY: Permission policy related to OBS.
      - AI_DATALAKE_VPC_POLICY: Permission policy related to VPC.
      - AI_DATALAKE_DCS_POLICY: Permission policy related to DCS.
      - AI_DATALAKE_DEW_POLICY: Permission policy related to DEW.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2Agency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2Agency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_names": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2Agency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  agency_name
    string    **Parameter Description**: Agency name.
    **Value Range**: Length 1-128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency_name": "string"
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
