# ModifyHbaConf

This API is used to modify the client access authentication configuration of an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/hba-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --after_conf.address
    required    string    body    **Definition**
    Range of IP addresses that match the record and can be accessed.
    **Constraints**
    - Currently, only the IP address/mask length format is supported.
    - If the DB engine version is V2.0-8.1.0 or later, IPv6 addresses can be configured for address.
    **Range**
    IPv4 and IPv6 addresses are supported. The IP address range can be expressed in the following format:
    IP-address/mask-length Example: 10.10.0.0/24 or 2001:250:250:250:250:250:250:175/128.
    **Default Value**:
    N/A
  --after_conf.database
    required    string    body    **Definition**
    Database that a record matches and can access. In the multi-tenancy scenario, this parameter specifies the PDB that a record matches and can access.   
    **Constraints**:
    N/A
    **Range**
    - all：The record matches all databases.
    - A specific database name or a list of databases separated by commas (,)
    
    replication: If a replication connection is requested, the record matches the connection. But this does not mean that the record matches any specific database. To use a database named replication, specify it in the database column.
    In a multi-tenant database, the value replication_pdb1 indicates that if a replication connection named pdb1 is requested, the matching is successful. The value replication takes effect only for non-PDBs.
    The PDB replication connection takes effect in replication_[pdbname] mode. pdbname indicates the name of the created PDB.
    To use a database named replication_pdb1, specify it in the database column.
    
    **Default Value**:
    N/A
  --after_conf.method
    required    string    body    **Definition**
    Authentication mode used for connection.
    **Constraints**:
    N/A
    **Range**
    User APIs support the following authentication modes:
    - reject：A connection is rejected unconditionally. It is often used to filter certain hosts.
    - md5：MD5 has lower security and poses security risks. Therefore, you are advised to use a more secure cryptographic algorithm. md5 is not supported by default. You can configure the password_encryption_type parameter.
    - sha256：The client is required to provide a SHA256-encrypted password for authentication. The password is encrypted based on the unidirectional SHA-256 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - sm3：The client is required to provide an SM3-encrypted password for authentication. The password is encrypted based on the one-way SM3 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - cert：A client certificate is used for authentication. In this mode, the SSL connection must be configured and the client must provide a valid SSL certificate. The user password is not required. The cert authentication mode supports only the hostssl client connection type.
    
    **Default Value**:
    N/A
  --after_conf.type
    required    string    body    **Definition**
    Client connection type.
    **Constraints**:
    N/A
    **Range**
    - host：The record accepts either a common TCP/IP-socket connection or a TCP/IP-socket connection encrypted through SSL.
    - hostssl：The record accepts only a TCP/IP socket connection encrypted through SSL.
    - hostnossl：The record accepts only a common TCP/IP socket connection.
    
    **Default Value**:
    N/A
  --after_conf.user
    required    string    body    **Definition**
    Users who match the record and are allowed to access databases.
    **Constraints**
    System users are not supported.
    **Range**
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
    **Default Value**:
    N/A
  --before_conf.address
    required    string    body    **Definition**
    Range of IP addresses that match the record and can be accessed.
    **Constraints**
    - Currently, only the IP address/mask length format is supported.
    - If the DB engine version is V2.0-8.1.0 or later, IPv6 addresses can be configured for address.
    **Range**
    IPv4 and IPv6 addresses are supported. The IP address range can be expressed in the following format:
    IP-address/mask-length Example: 10.10.0.0/24 or 2001:250:250:250:250:250:250:175/128.
    **Default Value**:
    N/A
  --before_conf.database
    required    string    body    **Definition**
    Database that a record matches and can access. In the multi-tenancy scenario, this parameter specifies the PDB that a record matches and can access.   
    **Constraints**:
    N/A
    **Range**
    - all：The record matches all databases.
    - A specific database name or a list of databases separated by commas (,)
    
    replication: If a replication connection is requested, the record matches the connection. But this does not mean that the record matches any specific database. To use a database named replication, specify it in the database column.
    In a multi-tenant database, the value replication_pdb1 indicates that if a replication connection named pdb1 is requested, the matching is successful. The value replication takes effect only for non-PDBs.
    The PDB replication connection takes effect in replication_[pdbname] mode. pdbname indicates the name of the created PDB.
    To use a database named replication_pdb1, specify it in the database column.
    
    **Default Value**:
    N/A
  --before_conf.method
    required    string    body    **Definition**
    Authentication mode used for connection.
    **Constraints**:
    N/A
    **Range**
    User APIs support the following authentication modes:
    - reject：A connection is rejected unconditionally. It is often used to filter certain hosts.
    - md5：MD5 has lower security and poses security risks. Therefore, you are advised to use a more secure cryptographic algorithm. md5 is not supported by default. You can configure the password_encryption_type parameter.
    - sha256：The client is required to provide a SHA256-encrypted password for authentication. The password is encrypted based on the unidirectional SHA-256 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - sm3：The client is required to provide an SM3-encrypted password for authentication. The password is encrypted based on the one-way SM3 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - cert：A client certificate is used for authentication. In this mode, the SSL connection must be configured and the client must provide a valid SSL certificate. The user password is not required. The cert authentication mode supports only the hostssl client connection type.
    
    **Default Value**:
    N/A
  --before_conf.type
    required    string    body    **Definition**
    Client connection type.
    **Constraints**:
    N/A
    **Range**
    - host：The record accepts either a common TCP/IP-socket connection or a TCP/IP-socket connection encrypted through SSL.
    - hostssl：The record accepts only a TCP/IP socket connection encrypted through SSL.
    - hostnossl：The record accepts only a common TCP/IP socket connection.
    
    **Default Value**:
    N/A
  --before_conf.user
    required    string    body    **Definition**
    Users who match the record and are allowed to access databases.
    **Constraints**
    System users are not supported.
    **Range**
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss ModifyHbaConf --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ModifyHbaConf --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "after_conf": {
      "address": "value",
      "database": "value",
      "method": "value",
      "type": "value",
      "user": "value"
    },
    "before_conf": {
      "address": "value",
      "database": "value",
      "method": "value",
      "type": "value",
      "user": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ModifyHbaConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
