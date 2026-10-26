# AttachV2AgencyPolicy

Attach policy to agency Agency Policy。This API is synchronous, with no companion API or special scenarios.

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/agencies/{{agency_name}}/policies`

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
  --policy_name
    required    string    body    **Parameter Description**: Permission policy name, specifying the permission policy to attach to the agency.
    **Constraints**: Does not support attaching required policies (AI_DATALAKE_COMMON_POLICY、AI_DATALAKE_SELF_POLICY、AI_DATALAKE_LAKEFORMATION_POLICY、AI_DATALAKE_LTS_POLICY）。
    **Value Range**: 
      - AI_DATALAKE_SMN_POLICY: Permission policy related to message notification functions, used to forward system notification messages to SMN.
      - AI_DATALAKE_AOM_POLICY: Permission policy related to AOM functions.
      - AI_DATALAKE_SWR_POLICY: Permission policy related to image package registration functions.
      - AI_DATALAKE_VPCEP_POLICY: Permission policy related to network connectivity functions.
      - AI_DATALAKE_DNS_POLICY: Permission policy related to DNS.
      - AI_DATALAKE_OBS_POLICY: Permission policy related to OBS.
      - AI_DATALAKE_VPC_POLICY: Permission policy related to VPC.
      - AI_DATALAKE_DCS_POLICY: Permission policy related to DCS.
      - AI_DATALAKE_DEW_POLICY: Permission policy related to DEW.
```

## Examples

```bash
hcloud AIDataLake AttachV2AgencyPolicy --cli-profile=profileName --agency_name=value --policy_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
