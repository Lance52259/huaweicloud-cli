# CreateDatakeyCapsule

This API is used to create a key capsule.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/datakey-capsule/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datakey_length
    required    string    body    **Definition**
    Length of the DEK to be created
    **Constraints**
    The value can be **256** or **128**.
    **Range**
    - **128**
    - **256**
    **Default Value**
    N/A
  --key_id
    required    string    body    **Definition**
    Key ID
    **Constraints**
    The value is in UUID format and must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --key_policy
    optional    string    body    **Definition**
    Select either the key policy ID or inline key policy.
    **Constraints**
    Only RSA public keys are supported.
    **Range**
    N/A
    **Default Value**
    N/A
  --policy_id
    optional    string    body    **Definition**
    Select either the key policy ID or inline key policy.
    **Constraints**
    Only RSA public keys are supported.
    **Range**
    N/A
    **Default Value**
    N/A
  --public_key
    optional    string    body    **Definition**
    Public key information, which is encrypted using the RSAES_OAEP_SHA_256 algorithm. If **public_key** is specified, KMS uses the public key to encrypt the plaintext DEK and returns the encrypted DEK.
    **Constraints**
    Only RSA public keys are supported.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateDatakeyCapsule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateDatakeyCapsule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datakey_length": "AES_256",
    "key_id": "17c05e99-a4c8-4c58-a28c-35fd656bf66b",
    "key_policy": "string",
    "policy_id": "f52e05f7-589a-4ba0-9597-e78fdb21a945",
    "public_key": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateDatakeyCapsule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  key_id
    string    **Definition**
    Key ID
    **Range**
    N/A
  datakey
    string    **Definition**
    Either **datakey** or **datakey_cipher** is returned. If **public_key** is not specified, **datakey** is returned.
    **Range**
    N/A
  datakey_cipher
    string    **Definition**
    Either **datakey** or **datakey_cipher** is returned. If **public_key** is specified, after **datakey** is encrypted using **public_key**, **datakey_cipher** is returned.
    **Range**
    N/A
  datakey_capsule
    string    **Definition**
    Key capsule
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datakey": "86056d6d",
  "datakey_capsule": "0101240039616632303030372d323433352d343738302d613265652d65333831623732643662623802800085b4616c6c6f7765645f6163636573735f706f696e74c0ba616c6c6f7765645f646174615f73656375726974795f7a6f6e65c0a8706f6c6963794964d92466353265303566372d353839612d346261302d393539372d653738666462323161393435af76616c69646974795f706572696f64c0a776657273696f6ea476312e30038c0005004800498d83d9aea3d35fe29ca26961b94777b6826b779ba94b226a09350eef143a2131376330356539392d613463382d346335382d613238632d33356664363536626636366200000000201f1e1d1c1b1a191817161514131211100f0e0d0c0b0a0908070605040302017508fb71b660b6754a2b2643e1e3ea907a6826d960cbe6c43a0e8da59e49c1c10448003046022100940a1678a6e622110b9bc83035820b55d6d261a4d6af7ca6d2d43a1af4362ea0022100bed1d9017e12f31a4a566ae3bd1615cb8da02f8ecfadc3369619d1000c7d1347",
  "datakey_cipher": "string",
  "key_id": "17c05e99-a4c8-4c58-a28c-35fd656bf66b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
