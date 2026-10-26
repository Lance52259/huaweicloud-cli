# CreateOIDCProviderV5

This API is used to create an IdP that supports OpenID Connect (OIDC).
The OIDC provider you create can be used as the principal in the trust policy of a trust agency to establish a trust relationship between Huawei Cloud and the OIDC provider.
You can use them without creating a separate IAM identity provider. You can directly use your identity provider to create a trust agency. For more information, see the identity provider section in the IAM User Guide.

When you create an IAM OIDC provider, you need to specify the following information:
- URL of the OIDC identity provider to be trusted.
- A list of client IDs (also known as audiences). It is used to identify applications that are allowed to use the OIDC provider for identity authentication.
- A list of tags attached to the specified IAM OIDC provider.
- A list of fingerprints of one or more server certificates used by the OIDC identity provider.

**Note:**
IAM uses our trusted root Certificate Authorities (CAs) library to verify the TLS certificate of the JSON Web Key Set (JWKS) endpoint. This ensures secure communication with OIDC IdPs. If your OIDC IdP relies on a certificate that is not signed by one of these trusted CAs, we will use the fingerprint set in the IdP configuration to ensure secure communication.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/oidc-providers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --client_ids.[N]
    required    array<string>    body    **Definition**
    List of client IDs, which are also called audiences. You can register multiple client IDs with the same provider.
    
    **Constraints**
    The list contains 1 to 100 elements, and each element contains 1 to 255 characters.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Name of an OIDC provider.
    
    **Constraints**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --url
    required    string    body    **Definition**
    Identity provider URL. The URL must start with **https://** and correspond to the **iss** (issuer) claim in the OpenID Connect ID token provided by the identity provider. According to the OIDC standard, the URL can contain path components but cannot contain query parameters. Typically, the URL consists of only a single host name and does not contain a port number, for example, **https://www.oidc.com** or **https://oidc.com**.
    
    **Constraints**
    Length range: 1 to 255.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description of an identity provider.
    
    **Constraints**
    The value contains 0 to 255 characters.
    
    **Range**
    The value cannot contain the following special characters: @#%&<>\$^*.
    
    **Default Value**
    N/A
  --thumbprints.[N]
    optional    array<string>    body    **Definition**
    List of server certificate fingerprints of an OIDC identity provider. The fingerprints in the list are SHA-1 hashes of X.509 certificates in hexadecimal encoding, each always being a 64-character string. Typically, this list contains only one fingerprint. However, IAM allows you to set up to five fingerprints for an OIDC provider. This allows you to securely rotate the identity provider's certificates. This parameter is optional. If it is not included, IAM retrieves and uses the top-level intermediate certificate authority (CA) fingerprint of the OIDC identity provider's server certificate. For more information about obtaining the OIDC provider's fingerprint, see the section about obtaining the OIDC provider's fingerprint in the IAM User Guide.
    
    **Constraints**
    The list contains 0 to 5 elements, and each element contains 64 characters.
    
    **Range**
    N/A
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM CreateOIDCProviderV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM CreateOIDCProviderV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_ids": [
      {}
    ],
    "description": "value",
    "name": "value",
    "thumbprints": [
      {}
    ],
    "url": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM CreateOIDCProviderV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  oidc_provider
    object    **Definition**
    OIDC provider.
    
    **Range**
    N/A
  oidc_provider.client_ids
    array    **Definition**
    List of client IDs.
    
    **Range**
    The array contains 1 to 100 elements. Each element contains 1 to 255 characters.
  oidc_provider.created_at
    string    **Definition**
    Time when a provider was created.
    
    **Range**
    N/A
  oidc_provider.description
    string    **Definition**
    Description of an identity provider.
    
    **Range**
    The value can contain a maximum of 255 characters and cannot contain the following special characters: @#%&<>\$^*.
  oidc_provider.name
    string    **Definition**
    Name of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, underscores (_), and hyphens (-).
  oidc_provider.provider_id
    string    **Definition**
    ID of an OIDC identity provider.
    
    **Range**
    The value must contain 1 to 64 characters, including only letters, digits, and hyphens (-).
  oidc_provider.thumbprints
    array    **Definition**
    List of server certificate fingerprints of an OIDC identity provider.
    
    **Range**
    The array contains 1 to 5 elements. Each element contains 64 characters, including letters and digits.
  oidc_provider.url
    string    **Definition**
    URL of an OIDC identity provider.
    
    **Range**
    The value can contain 1 to 255 characters.
  oidc_provider.urn
    string    **Definition**
    Uniform resource name.
    
    **Range**
    The value can contain 16 to 1,500 characters, including only letters, digits, and the following special characters: /=_:-.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "oidc_provider": {
    "client_ids": [
      "string"
    ],
    "created_at": "string",
    "description": "string",
    "name": "string",
    "provider_id": "string",
    "thumbprints": [
      "string"
    ],
    "url": "string",
    "urn": "string"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
