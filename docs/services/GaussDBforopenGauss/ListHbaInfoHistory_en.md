# ListHbaInfoHistory

This API is used to query the modification history of the client access authentication configuration of an instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/hba-info/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --end_time
    optional    string    query    **Definition**:
    End time of the query period. The format is yyyy-mm-dd hh:mm:ss.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed per page.
    **Constraints**:
    N/A
    **Range**
    [1, 100]
    **Default Value**:
    10
  --offset
    optional    integer    query    **Definition**
    Offset for pagination. The query starts from the next piece of data indexed by this parameter. For example, if this parameter is set to 1 and limit is set to 10, only the 11th to 20th records on the 2nd page are displayed.
    **Constraints**:
    N/A
    **Range**
    ≥0
    **Default Value**:
    0
  --start_time
    optional    string    query    **Definition**:
    Start time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListHbaInfoHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListHbaInfoHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListHbaInfoHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  hba_histories.[N].id
    string    **Definition**:
    ID of the modification record of a client access authentication configuration.
    **Range**:
    N/A
  hba_histories.[N].status
    string    **Definition**:
    Status of the client access authentication configuration modification.
    **Range**:
     - success：The modification is successful.
     - failed：The modification fails.
  hba_histories.[N].time
    string    **Definition**:
    Modification time. The format is yyyy-mm-dd hh:mm:ss.
    **Range**:
    N/A
  hba_histories.[N].fail_reason
    string    **Definition**:
    Reason for modification failure.
    **Range**:
    N/A
  hba_histories.[N].before_confs.[N].type
    string    **Definition**:
    Client connection type.
    **Range**:
    - host：The record accepts either a common TCP/IP-socket connection or a TCP/IP-socket connection encrypted through SSL.
    - hostssl：The record accepts only a TCP/IP socket connection encrypted through SSL.
    - hostnossl：The record accepts only a common TCP/IP socket connection.
  hba_histories.[N].before_confs.[N].database
    string    **Definition**:
    Database that a record matches and can access. In the multi-tenancy scenario, this parameter specifies the PDB that a record matches and can access.
    
    **Range**:
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
    
    replication: If a replication connection is requested, the record matches the connection. But this does not mean that the record matches any specific database. To use a database named replication, specify it in the database column.
    In a multi-tenant database, the value replication_pdb1 indicates that if a replication connection named pdb1 is requested, the matching is successful. The value replication takes effect only for non-PDBs.
    The PDB replication connection takes effect in replication_[pdbname] mode. pdbname indicates the name of the created PDB.
    To use a database named replication_pdb1, specify it in the database column.
  hba_histories.[N].before_confs.[N].user
    string    **Definition**:
    Users who match the record and are allowed to access databases.
    **Range**:
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
  hba_histories.[N].before_confs.[N].address
    string    **Definition**:
    Range of IP addresses that match the record and can be accessed.
    **Range**:
    IPv4 and IPv6 addresses are supported. The IP address range can be expressed in the following format:
    IP-address/mask-length Example: 10.10.0.0/24 or 2001:250:250:250:250:250:250:175/128.
  hba_histories.[N].before_confs.[N].method
    string    **Definition**:
    Authentication mode used for connection.
    **Range**:
    User APIs support the following authentication modes:
    - reject：A connection is rejected unconditionally. It is often used to filter certain hosts.
    - md5：MD5 has lower security and poses security risks. Therefore, you are advised to use a more secure cryptographic algorithm. md5 is not supported by default. You can configure the password_encryption_type parameter.
    - sha256：The client is required to provide a SHA256-encrypted password for authentication. The password is encrypted based on the unidirectional SHA-256 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - sm3：The client is required to provide an SM3-encrypted password for authentication. The password is encrypted based on the one-way SM3 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - cert：A client certificate is used for authentication. In this mode, the SSL connection must be configured and the client must provide a valid SSL certificate. The user password is not required. The cert authentication mode supports only the hostssl client connection type.
  hba_histories.[N].after_confs.[N].type
    string    **Definition**:
    Client connection type.
    **Range**:
    - host：The record accepts either a common TCP/IP-socket connection or a TCP/IP-socket connection encrypted through SSL.
    - hostssl：The record accepts only a TCP/IP socket connection encrypted through SSL.
    - hostnossl：The record accepts only a common TCP/IP socket connection.
  hba_histories.[N].after_confs.[N].database
    string    **Definition**:
    Database that a record matches and can access. In the multi-tenancy scenario, this parameter specifies the PDB that a record matches and can access.
    
    **Range**:
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
    
    replication: If a replication connection is requested, the record matches the connection. But this does not mean that the record matches any specific database. To use a database named replication, specify it in the database column.
    In a multi-tenant database, the value replication_pdb1 indicates that if a replication connection named pdb1 is requested, the matching is successful. The value replication takes effect only for non-PDBs.
    The PDB replication connection takes effect in replication_[pdbname] mode. pdbname indicates the name of the created PDB.
    To use a database named replication_pdb1, specify it in the database column.
  hba_histories.[N].after_confs.[N].user
    string    **Definition**:
    Users who match the record and are allowed to access databases.
    **Range**:
    - all：The record matches all users.
    - A specific database username or a list of users separated by commas (,)
  hba_histories.[N].after_confs.[N].address
    string    **Definition**:
    Range of IP addresses that match the record and can be accessed.
    **Range**:
    IPv4 and IPv6 addresses are supported. The IP address range can be expressed in the following format:
    IP-address/mask-length Example: 10.10.0.0/24 or 2001:250:250:250:250:250:250:175/128.
  hba_histories.[N].after_confs.[N].method
    string    **Definition**:
    Authentication mode used for connection.
    **Range**:
    User APIs support the following authentication modes:
    - reject：A connection is rejected unconditionally. It is often used to filter certain hosts.
    - md5：MD5 has lower security and poses security risks. Therefore, you are advised to use a more secure cryptographic algorithm. md5 is not supported by default. You can configure the password_encryption_type parameter.
    - sha256：The client is required to provide a SHA256-encrypted password for authentication. The password is encrypted based on the unidirectional SHA-256 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - sm3：The client is required to provide an SM3-encrypted password for authentication. The password is encrypted based on the one-way SM3 of salt (a random number sent from the server to the client) when being transmitted, enhancing the security.
    - cert：A client certificate is used for authentication. In this mode, the SSL connection must be configured and the client must provide a valid SSL certificate. The user password is not required. The cert authentication mode supports only the hostssl client connection type.
  total_count
    integer    **Definition**:
    Total number of records.
    **Range**:
    [0,2^31 – 1]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hba_histories": [
    {
      "after_confs": [
        {
          "address": "192.168.0.0/16",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "0.0.0.0/0",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.0.0/16",
          "database": "replication",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.1.1/12",
          "database": "replication",
          "method": "sm3",
          "type": "host",
          "user": "all"
        }
      ],
      "before_confs": [
        {
          "address": "192.168.0.0/16",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "0.0.0.0/0",
          "database": "all",
          "method": "sha256",
          "type": "host",
          "user": "all"
        },
        {
          "address": "192.168.0.0/16",
          "database": "replication",
          "method": "sha256",
          "type": "host",
          "user": "all"
        }
      ],
      "fail_reason": null,
      "id": "96a38cb9-c3e5-4d42-a3ed-21118a8fa84a",
      "status": "success",
      "time": "2025-09-04 01:19:52"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
