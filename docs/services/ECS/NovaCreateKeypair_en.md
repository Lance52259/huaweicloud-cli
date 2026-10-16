# NovaCreateKeypair

This API is used to create an SSH key pair or import a public key to generate a key pair.

After a private SSH key is created, download the private key to a local directory. Then, you can use this private key to log in to the ECS. To ensure ECS security, the private key can be downloaded only once. Keep it secure.

Only the user that created the key pair can view it. If the key pair is created by an IAM user, the IAM account of the user and the other users of the same account cannot view the key pair.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST /v2.1/{{project_id}}/os-keypairs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --keypair.name
    required    string    body    Specifies the key pair name.
    
    The new key pair name cannot be the same as an existing one.
  --keypair.public_key
    optional    string    body    Specifies the imported public key.
    
    It is recommended that the length of the imported public key be less than or equal to 1024 bytes.
    
    NOTE:
    If the length of the public key to be imported exceeds 1024 bytes, importing the public key will fail.
  --keypair.type
    optional    string    body    Specifies the key type. The value is ssh or x509.
    
    This parameter is supported in microversion 2.2 and later.
  --keypair.user_id
    optional    string    body    Specifies the user ID of the key.
    
    This parameter is supported in microversion 2.10 and later.
```

## Examples

1. Run `hcloud ECS NovaCreateKeypair --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaCreateKeypair --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "keypair": {
      "name": "value",
      "public_key": "value",
      "type": "value",
      "user_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS NovaCreateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keypair.fingerprint
    string    Specifies fingerprint information about the key pair.
  keypair.name
    string    Specifies the key pair name.
  keypair.public_key
    string    Specifies information about the public key.
  keypair.private_key
    string    Specifies information about the private key.
    
    The information about the private key is contained in the response for creating an SSH key.
    The information about the private key is not contained in the response for importing an SSH key.
  keypair.user_id
    string    Specifies the ID of the user to which the key pair belongs.
  keypair.type
    string    Specifies the key type. The value is ssh or x509.
    
    This parameter is supported in microversion 2.2 and later.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypair": {
    "fingerprint": "fc:47:b5:c3:7d:25:32:d5:d2:0c:19:f9:62:ac:8c:5a",
    "name": "demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----\n******\n-----END RSA PRIVATE KEY-----\n",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDWNgTxQYeBzK9LYy4IakX7IsIl5j5zqR6BU2GJaEg3RK6dlS7rKFQhvy/V/1emK+GT/7P8up9VsMZ9Dx6PBOLow5p+2/wGsMlwDJpWiQ8zNnEMg+u/Ar/ZhYHAMyKEAOOJxIcnPoUgxfNdj/eiXV98AabsBdUA7QD30Og8F4Bmn2lii/WD9KbQQVjb7kbB3gNIJpGTUcoX73arorqkq/ppaLRmmwMJ7bTIGl8/0MWU2Dy+eTByOaDMb2htbB+j8ZXyEu7Oooy0NaSd+PNHv3PZ9OIVO7gd1lyoTRvCMK/F346+zmZtk5EASSOx5RifnSwk3NtugVjXs9GMJfFLBRib Generated-by-Nova\n",
    "type": "ssh",
    "user_id": "6fc0d2cbbfab40b199874b97097e913d"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
