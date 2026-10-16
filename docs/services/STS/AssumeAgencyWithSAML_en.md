# AssumeAgencyWithSAML

A set of temporary security credentials returned for users who have passed SAML authentication response. This operation provides a mechanism that allows any external SAML identity provider to access Huawei Cloud using the temporary security credentials of a trust agency, without using the credentials of an IAM user.

**Session duration:**
By default, the temporary security credentials created using AssumeAgencyWithSAML are valid for one hour. The final session duration is determined as the shortest among the optional **duration_seconds** parameter, the value of **SessionNotOnOrAfter** in the SAML authentication response, and the value of **SessionDuration**. The session duration cannot exceed the maximum session duration set for the agency. The value of **duration_seconds** ranges from 900 seconds (15 minutes) to the maximum session duration set for the trust agency. The maximum session duration ranges from 1 hour to 12 hours. Note: The agency chain limits your session duration to a maximum of one hour. When you use the AssumeAgency API to switch the agency chain, if you provide a value of **duration_seconds** greater than one hour, the operation will fail.

**Permission:**
You do not need to use a Huawei Cloud credential to call AssumeAgencyWithSAML. The identity of the caller is verified using the key in the SAML provider metadata document you uploaded.
You can use the **policy** and **policy_ids** parameters to pass custom policies and existing identity policies to limit the permissions of the temporary security credentials obtained in this session. The final permissions of the temporary security credentials are the intersection of the policies specified by **policy** and **policy_ids** and the identity policies attached to the trust agency.

**Tag:**
If the **sts::tagSession** action is added to the trust policy of a trust agency, you can configure your identity provider to pass attributes as session tags to the SAML assertion. Each session tag consists of a key and a value. You can pass up to 20 session tags. A session tag key in plain text format can contain a maximum of 128 characters, and a value can contain a maximum of 255 characters. You can also pass session tags with the same names as the tags on the trust agency. In this case, the session tags will overwrite the trust agency tags with the same keys. You can set session tags to be transitive. Transitive session tags are retained throughout the role chain.

**SAML configuration:**
Before your application can call AssumeAgencyWithSAML, you must create a SAML provider and a trust agency in IAM using your account, specify the SAML provider in the trust policy of the trust agency, and configure your SAML identity provider to issue the claims required by IAM.

- Service: STS (STS)
- API Version: v1
- Request: `POST /v5/agencies/assume-with-saml`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_urn
    required    string    body    **Definition**:
    URN of a target trust agency.
    
    **Constraints**:
    The value contains 0 to 1,500 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --provider_urn
    required    string    body    **Definition**:
    URN of the SAML provider.
    
    **Constraints**:
    The value contains 0 to 1,500 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --saml_assertion
    required    string    body    **Definition**:
    Base64-encoded SAML authentication response provided by the SAML identity provider.
    
    **Constraints**:
    The value contains 4 to 100,000 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --duration_seconds
    optional    integer    body    **Definition**:
    Validity period (in seconds) of the obtained temporary security credential.
    
    **Constraints**:
    Validity period (in seconds) of the obtained temporary security credential. Note that the duration must be less than the maximum session duration set for the trust agency. The final session duration will be determined as the shortest among **duration_seconds**, the value of **SessionNotOnOrAfter** in the SAML authentication response, and the value of **SessionDuration**.
    
    **Range**:
    The value ranges from 900 to 43200.
    
    **Default Value**:
    The default value is 3600.
  --policy
    optional    string    body    **Definition**:
    Custom policy.
    
    **Constraints**:
    The permission scope of the temporary security credential obtained in this session cannot exceed the permission scope specified in the custom policy.
    The value contains 2 to 2,048 characters.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --policy_ids.[N]
    optional    array<string>    body    **Definition**:
    List of preset policies. The permission scope of the temporary security credential obtained in this session cannot exceed the permissions specified in the preset policies.
    
    **Constraints**:
    N/A.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
```

## Examples

1. Run `hcloud STS AssumeAgencyWithSAML --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud STS AssumeAgencyWithSAML --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency_urn": "value",
    "duration_seconds": 1,
    "policy": "value",
    "policy_ids": [
      {}
    ],
    "provider_urn": "value",
    "saml_assertion": "value"
  }
}
```

```bash
hcloud STS AssumeAgencyWithSAML --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{account_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "audience": "https://auth.huaweicloud.com/authui/saml",
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  },
  "issuer": "https://demo-idp.com",
  "name_qualifier": "OB60V...5Ke5EnHU=",
  "source_identity": "DevUser123",
  "subject": "demo@example.com",
  "subject_type": "persistent"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
