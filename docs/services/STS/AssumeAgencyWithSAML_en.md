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

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_urn
    required    string    body    **Definition**
    URN of the target trust agency, which can be obtained on the **Agencies** page of the new IAM console.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains a maximum of 1,500 characters.
    
    **Default Value**
    N/A
  --provider_urn
    required    string    body    **Definition**
    URN of the SAML provider, which can be obtained from the **Identity Providers** page on the new IAM console.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains a maximum of 1,500 characters.
    
    **Default Value**
    N/A
  --saml_assertion
    required    string    body    **Definition**
    Base64-encoded SAML authentication response provided by the SAML identity provider.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 4 to 100,000 characters, including only letters, digits, plus signs (+), and slashes (/). It may optionally end with 0 to 2 equal signs (=).
    
    **Default Value**
    N/A
  --duration_seconds
    optional    integer    body    **Definition**
    Validity period (in seconds) of the obtained temporary security credential.
    
    **Constraints**
    Note that the duration must be less than the maximum session duration set for the trust agency. The final session duration will be determined as the shortest among **duration_seconds**, the value of **SessionNotOnOrAfter** in the SAML authentication response, and the value of **SessionDuration**.
    
    **Range**
    The value ranges from **900** to **43200**.
    
    **Default Value**
    The default value is **3600**.
  --policy
    optional    string    body    **Definition**
    Custom policy, which is used to further restrict the permission scope of temporary security credentials.
    
    **Constraints**
    The permission scope of the temporary security credential obtained in this session cannot exceed the permission scope specified in the custom policy.
    The value contains 2 to 4,096 characters.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --policy_ids.[N]
    optional    array<string>    body    **Definition**
    Preset policy.
    
    **Constraints**
    The permission scope of the temporary security credential obtained in this session cannot exceed the permission scope specified in the preset policy.
    The value contains 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-), and must contain at least one character.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud STS AssumeAgencyWithSAML --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud STS AssumeAgencyWithSAML --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_urn": "string",
    "duration_seconds": 0,
    "policy": "string",
    "policy_ids": [
      {}
    ],
    "provider_urn": "string",
    "saml_assertion": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud STS AssumeAgencyWithSAML --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  source_identity
    string    **Definition**:
    Identity declared by the value of the SourceIdentity attribute in the SAML assertion.
    
    **Constraints**:
    N/A.
  assumed_agency
    string    **Definition**:
    Trust agency session information.
    
    **Range**:
    N/A
  assumed_agency.urn
    string    **Definition**:
    URN of the trust agency session.
    
    **Range**:
    N/A.
  assumed_agency.id
    string    **Definition**:
    Unique identifier of a trust agency session, including the trust agency ID and trust agency session name.
    
    **Range**:
    N/A.
  credentials
    string    **Definition**:
    Generated temporary security credentials.
    
    **Constraints**:
    N/A.
  credentials.access_key_id
    string    **Definition**:
    AK of the temporary security credential.
    
    **Range**:
    N/A.
  credentials.expiration
    string    **Definition**:
    Expiration time of the temporary security credential.
    
    **Range**:
    N/A.
  credentials.secret_access_key
    string    **Definition**:
    SK of the temporary security credential.
    
    **Range**:
    N/A.
  credentials.security_token
    string    **Definition**:
    **security_token** of the temporary security credential.
    
    **Range**:
    N/A.
  audience
    string    **Definition**:
    Recipient attribute value of the SubjectConfirmationData element in the SAML assertion.
    
    **Constraints**:
    N/A.
  issuer
    string    **Definition**:
    Value of the Issuer element in the SAML assertion.
    
    **Constraints**:
    N/A.
  name_qualifier
    string    **Definition**:
    Hash value of the following three parts: issuer, Huawei Cloud account ID, and SAML provider name (the last part of the URN) in IAM. The combination of **name_qualifier** and **subject** can be used to uniquely identify a user. The following pseudocode shows how to calculate the hash value: BASE64 (SHA1 ("https://example.com/saml" + "8c1eef3a241945f69c3d3axxxxxxxxxx" + "/MySAMLIdPName"))
    
    **Constraints**:
    N/A.
  subject
    string    **Definition**:
    Value of the NameID element of the Subject element in the SAML assertion.
    
    **Constraints**:
    N/A.
  subject_type
    string    **Definition**:
    Format of the NameID, defined by the Format attribute of the NameID element in the SAML assertion. A typical example of the format is **transient** or **persistent**. If the format contains the prefix **urn:oasis:names:tc:SAML:2.0:nameid-format**, the prefix will be removed. For example, **urn:oasis:names:tc:SAML:2.0:nameid-format:transient** will be returned as **transient**. If the format contains any other prefix, the format is returned without any modification.
    
    **Constraints**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{account_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "audience": "https://auth.huaweicloud.com/authui/v5/saml",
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
