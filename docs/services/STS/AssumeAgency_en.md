# AssumeAgency

This API is used to obtain a temporary security credential through an agency or trust agency. The temporary security credential can be used to control access to cloud resources.

- Service: STS (STS)
- API Version: v1
- Request: `POST /v5/agencies/assume`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**:
    **security_token** field of a temporary security credential.
    
    **Constraints**:
    When an API is called using a temporary security credential, the HTTP header **X-Security-Token** must be provided.
    
    **Range**:
    N/A
    
    **Default Value**:
    N/A
  --agency_session_name
    required    string    body    **Definition**
    Name of the assumed-agency session.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 2 to 128 characters, including only letters, digits, and the following special characters: _+=,.@-
    
    **Default Value**
    N/A
  --agency_urn
    required    string    body    **Definition**
    URN of the target agency, which can be obtained on the **Agencies** page of the IAM console.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains a maximum of 1,500 characters. It consists of five segments separated by colons (:). Segment 1 must contain at least 1 character; Segment 2 must contain 0–255 characters; Segment 3 must contain 1–64 characters; Segment 4 must contain 1–64 characters; Segment 5 must contain at least 1 any character. Segments 1–4 may include letters, digits, and special characters (+/=-_); Segment 2 additionally allows asterisks (*).
    
    **Default Value**
    N/A
  --duration_seconds
    optional    integer    body    **Definition**
    Validity period (in seconds) of the obtained temporary security credential.
    
    **Constraints**
    Note that the duration must be less than the maximum session duration set for the agency (which can be obtained on the **Agencies** page of the IAM console) and cannot exceed 3,600 seconds when the X-Security-Token header is carried.
    
    **Range**
    The value ranges from **900** to **43200**.
    
    **Default Value**
    The default value is **3600**.
  --external_id
    optional    string    body    **Definition**
    External ID, which prevents confused deputy issues.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 2 to 1,224 characters, including only letters, digits, and the following special characters: _+=,.@:/-
    
    **Default Value**
    N/A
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
  --provided_contexts.[N].context_assertion
    optional    string    body    **Definition**:
    Trusted context assertion that is signed and encrypted.
    
    **Constraints**:
    N/A.
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --provided_contexts.[N].context_provider_urn
    optional    string    body    **Definition**:
    URN of the provider that generated the trusted context assertion.
    
    **Constraints**:
    The value can contain up to 1,500 characters. The format consists of five segments separated by ":". Each segment can contain only uppercase and lowercase letters, digits, "+", "/", "=", "-", and "_" (segment 2 can also contain "*"). The length limits are as follows: segment 1 contains at least 1 character, segment 2 contains 0 to 255 characters, segment 3 contains 1 to 64 characters, segment 4 contains 1 to 64 characters, and segment 5 contains at least 1 character (any character).
    
    **Range**:
    N/A.
    
    **Default Value**:
    N/A.
  --serial_number
    optional    string    body    **Definition**
    Serial number of the MFA device bound to the caller. On the IAM console, choose **Users** > **Security Settings** > **Multi-Factor Authentication (MFA)** to obtain the value.
    
    **Constraints**
    N/A
    
    **Range**
    The value can contain 9 to 256 characters. Only letters, digits, and special characters (_+=/:,.@-) are allowed.
    
    **Default Value**
    N/A
  --source_identity
    optional    string    body    **Definition**
    Identity declared by the initial caller in the tracing.
    
    **Constraints**
    N/A
    
    **Range**
    The value can contain 2 to 64 characters, including only letters, digits, and the following special characters: _+=,.@-
    
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    Tag key.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 1 to 128 characters. Only letters, digits, spaces, and the following special 
    characters are allowed: _.:=+-@/. The value cannot start with &#95;sys&#95;.
    
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    Tag value.
    
    **Constraints**
    N/A
    
    **Range**
    The value contains 0 to 255 characters. Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@ The value can be an empty string but cannot be null.
    
    **Default Value**
    N/A
  --token_code
    optional    string    body    **Definition**
    Six-digit number of the MFA device bound to the caller.
    
    **Constraints**
    Only six digits are allowed.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --transitive_tag_keys.[N]
    optional    array<string>    body    **Definition**
    List of tag keys that are continuously transparently transmitted along with the temporary security credential call chain.
    
    **Constraints**
    The array can contain a maximum of 20 elements.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud STS AssumeAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud STS AssumeAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_session_name": "string",
    "agency_urn": "string",
    "duration_seconds": 0,
    "external_id": "string",
    "policy": "string",
    "policy_ids": [
      {}
    ],
    "provided_contexts": [
      {
        "context_assertion": "string",
        "context_provider_urn": "iam::system:contextProvider:IdentityCenter"
      }
    ],
    "serial_number": "string",
    "source_identity": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "token_code": "string",
    "transitive_tag_keys": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud STS AssumeAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  source_identity
    string    **Definition**:
    Identity declared by the initial caller in the call chain.
    
    **Range**:
    N/A.
  assumed_agency
    string    **Definition**:
    Information about an agency session or trust agency session.
    
    **Range**:
    N/A.
  assumed_agency.urn
    string    **Definition**:
    URN of an agency session or trust agency session.
    
    **Range**:
    N/A
  assumed_agency.id
    string    **Definition**:
    Unique identifier of an agency session or trust agency session, including the agency ID and agency session name.
    
    **Range**:
    N/A
  credentials
    string    **Definition**:
    Generated temporary security credential.
    
    **Range**:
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "assumed_agency": {
    "id": "{agency_id}:{agency_session_name}",
    "urn": "sts::{domain_id}::assumed-agency:{agency_name}/{agency_session_name}"
  },
  "credentials": {
    "access_key_id": "HSTANO...XBS55JLJ3",
    "expiration": "2022-09-07T03:27:51.158Z",
    "secret_access_key": "EoWCQrr...SCcw4Whkt2aXKWAr",
    "security_token": "hQpjbi1XXXXXX...XXXXXKbhBbA0TQ=="
  }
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
