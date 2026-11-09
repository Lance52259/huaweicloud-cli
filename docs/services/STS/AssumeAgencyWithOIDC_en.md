# AssumeAgencyWithOIDC

A set of temporary security credentials returned for users who have passed OIDC identity provider token authentication. This operation provides a mechanism that allows any external compatible OIDC identity provider to access Huawei Cloud using the temporary security credentials of a trust agency, without using the credentials of an IAM user.

**Session duration:**
By default, the temporary security credentials created using AssumeAgencyWithOIDC are valid for one hour. You can use the optional **duration_seconds** parameter to specify the session duration. The value of **duration_seconds** ranges from 900 seconds (15 minutes) to the maximum session duration set for the trust agency. The maximum session duration ranges from 1 hour to 12 hours. Note: The agency chain limits your session duration to a maximum of one hour. When you use the AssumeAgency API to switch the agency chain, if you provide a value of **duration_seconds** greater than one hour, the operation will fail.

**Permission:**
You do not need to use a Huawei Cloud credential to call AssumeAgencyWithOIDC. The identity of the caller is verified using the public key in your JWKS endpoint.
You can use the **policy** and **policy_ids** parameters to pass custom policies and existing identity policies to limit the permissions of the temporary security credentials obtained in this session. The final permissions of the temporary security credentials are the intersection of the policies specified by **policy** and **policy_ids** and the identity policies attached to the trust agency.

**Tag:**
If the **sts::tagSession** action is added to the trust policy of a trust agency, you can configure your identity provider to pass attributes as session tags to your ID token. Each session tag consists of a key and a value. You can pass up to 20 session tags. A session tag key in plain text format can contain a maximum of 128 characters, and a value can contain a maximum of 255 characters. You can also pass session tags with the same names as the tags on the trust agency. In this case, the session tags will overwrite the trust agency tags with the same keys. You can set session tags to be transitive. Transitive session tags are retained throughout the role chain.

**Identity:**
Before your application can call AssumeAgencyWithOIDC, you must create an OIDC provider and a trust agency in IAM using your account, specify the OIDC provider in the trust policy of the trust agency, and configure your OIDC identity provider to issue the ID token required by IAM.

- Service: STS (STS)
- API Version: v1
- Request: `POST /v5/agencies/assume-with-oidc`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_session_name
    required    string    body    **Definition**
    Name of a trust agency session.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 2 to 128 characters, including only letters, digits, and the following special characters: _+=,.@-
    
    **Default Value**
    N/A
  --agency_urn
    required    string    body    **Definition**
    URN of the target trust agency, which can be obtained on the **Agencies** page of the new IAM console.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains a maximum of 1,500 characters.
    
    **Default Value**
    N/A
  --id_token
    required    string    body    **Definition**
    OIDC token provided by an identity provider.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 4 to 20,000 characters.
    
    **Default Value**
    N/A
  --provider_urn
    required    string    body    **Definition**
    URN of the OIDC provider, which can be obtained from the **Identity Providers** page on the new IAM console.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains a maximum of 1,500 characters. It consists of five segments separated by colons (:). Segment 1 must contain at least 1 character; Segment 2 must contain 0–255 characters; Segment 3 must contain 1–64 characters; Segment 4 must contain 1–64 characters; Segment 5 must contain at least 1 any character. Segments 1–4 may include letters, digits, and special characters (+/=-_); Segment 2 additionally allows asterisks (*).
    
    **Default Value**
    N/A
  --duration_seconds
    optional    integer    body    **Definition**:
    Validity period (in seconds) of the obtained temporary security credential.
    
    **Constraints**:
    Note that the duration must be less than the maximum session duration set for the agency and cannot exceed 3,600 seconds when the X-Security-Token header is carried.
    
    **Range**:
    The value ranges from 900 to 43200.
    
    **Default Value**:
    The default value is 3600.
  --policy
    optional    string    body    **Definition**
    Custom policy, which is used to further restrict the permission scope of temporary security credentials.
    
    **Constraints**
    The permission scope of the temporary security credential obtained in this session cannot exceed the permission scope specified in the custom policy.
    
    **Range**
    The value contains 2 to 4,096 characters.
    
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

Run `hcloud STS AssumeAgencyWithOIDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud STS AssumeAgencyWithOIDC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_session_name": "string",
    "agency_urn": "string",
    "duration_seconds": 0,
    "id_token": "string",
    "policy": "string",
    "policy_ids": [
      {}
    ],
    "provider_urn": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud STS AssumeAgencyWithOIDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  source_identity
    string    **Definition**:
    Identity declared in the OIDC token returned by the identity provider.
    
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
    Expected audience of the OIDC token (also called client ID), which is usually the client identifier distributed to an application.
    
    **Constraints**:
    N/A.
  provider
    string    **Definition**:
    Identity provider URN.
    
    **Range**:
    N/A.
  subject_from_id_token
    string    **Definition**:
    Unique user identifier returned by an identity provider, that is, the value of **sub** (subject) in the OIDC token.
    
    **Range**:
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
  "audience": "client-id-test",
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  },
  "provider": "iam::{account_id}:oidcProvider:test",
  "source_identity": "DevUser123",
  "subject_from_id_token": "sub-sample"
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
