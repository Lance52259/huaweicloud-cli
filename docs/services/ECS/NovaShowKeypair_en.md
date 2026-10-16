# NovaShowKeypair

This API is used to query a specified SSH key pair based on the SSH key pair name.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/os-keypairs/{{keypair_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --keypair_name
    required    string    path    Specifies the key pair name.
```

## Examples

```bash
hcloud ECS NovaShowKeypair --cli-profile=profileName --project_id=value --keypair_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  keypair.public_key
    string    Specifies information about the public key.
  keypair.name
    string    Specifies the key pair name.
  keypair.fingerprint
    string    Specifies fingerprint information about the key pair.
  keypair.created_at
    string    Specifies the time when the key pair was created.
  keypair.deleted
    boolean    Specifies whether a key pair has been deleted.
    
    true: indicates that the key has been deleted.
    false: indicates that the key is not deleted.
  keypair.deleted_at
    string    Specifies the time when the key pair was deleted.
  keypair.id
    integer    Specifies the key pair ID.
  keypair.updated_at
    string    Specifies the time when the key pair was updated.
  keypair.user_id
    string    Specifies information about the user to which the key pair belongs.
  keypair.type
    string    Specifies the key type, which is ssh by default.
    
    This parameter is supported in microversion 2.2 and later.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "keypair": {
    "created_at": "2014-05-07T12:06:13.681238",
    "deleted": false,
    "deleted_at": null,
    "fingerprint": "9d:00:f4:d7:26:6e:52:06:4c:c1:d3:1d:fd:06:66:01",
    "id": 1,
    "name": "keypair-3582d8b7-e588-4aad-b7f7-f4e76f0e4314",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDYJrTVpcMwFqQy/oMvtUSRofZdSRHEwrsX8AYkRvn2ZnCXM+b6+GZ2NQuuWj+ocznlnwiGFQDsL/yeE+/kurqcPJFKKp60mToXIMyzioFxW88fJtwEWawHKAclbHWpR1t4fQ4DS+/sIbX/Yd9btlVQ2tpQjodGDbM9Tr9/+/3i6rcR+EoLqmbgCgAiGiVV6VbM2Zx79yUwd+GnQejHX8BlYZoOjCnt3NREsITcmWE9FVFy6TnLmahs3FkEO/QGgWGkaohAJlsgaVvSWGgDn2AujKYwyDokK3dXyeX3m2Vmc3ejiqPa/C4nRrCOlko5nSgV/9IXRx1ERImsqZnE9usB Generated-by-Nova\n",
    "updated_at": null,
    "user_id": "fake"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
