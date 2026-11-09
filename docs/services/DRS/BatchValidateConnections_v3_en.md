# BatchValidateConnections

This API is used to test connections in batches.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N].db_password
    required    string    body    Database password.
  --jobs.[N].db_type
    required    string    body    Database type.
  --jobs.[N].db_user
    required    string    body    Database account.
  --jobs.[N].end_point_type
    required    string    body    Source database: so; destination database: ta
  --jobs.[N].id
    required    string    body    Task ID.
  --jobs.[N].ip
    required    string    body    Database IP address.
  --jobs.[N].net_type
    required    string    body    Network type.
  --jobs.[N].customized_dns.dns_ip
    optional    string    body    This API is used to set DNS server IP address.
  --jobs.[N].customized_dns.is_set_dns
    optional    boolean    body    Specifies whether to set your own DNS server.
  --jobs.[N].customized_dns.set_dns_action
    optional    string    body    Behavior of setting your own DNS server.
    - add: Add a customized DNS server IP address.
    - keep: Retain the customized DNS server IP address.
    - update: Update the customized DNS server IP address. (The update takes effect when the DNS server IP address changes.)
    - recover: Restore the default DNS server IP address. (Restoration may cause domain name resolution failures. Exercise caution when performing this operation.)
  --jobs.[N].db_name
    optional    string    body    Database user name, which is the DDS authentication database or the service name of the Oracle database.
  --jobs.[N].db_port
    optional    integer    body    Database port number. This parameter must be set to 0 for Mongo and DDS.
  --jobs.[N].inst_id
    optional    string    body    RDS instance ID. This parameter is mandatory for an RDS instance.
  --jobs.[N].kafka_security_config.delegation_tokens
    optional    boolean    body    Whether to use token authentication. This parameter is valid only when the security protocol is set to SASL_SSL or SASL_PLAINTEXT and the SASL mechanism is set to SCRAM-SHA-256 or SCRAM-SHA-512.
  --jobs.[N].kafka_security_config.enable_key_store
    optional    boolean    body    Whether to enable two-way SSL authentication.
  --jobs.[N].kafka_security_config.endpoint_algorithm
    optional    string    body    Host name endpoint identification algorithm, which specifies the endpoint identification algorithm for verifying the server host name using the server certificate. If this parameter is left blank, host name verification is disabled. Kafka field: ssl.endpoint.identification.algorithm.
  --jobs.[N].kafka_security_config.key_password
    optional    string    body    Keystore private key password. This parameter is mandatory when two-way SSL authentication is enabled and set_private_key_password is set to true. Kafka field: ssl.key.password.
  --jobs.[N].kafka_security_config.key_store_key
    optional    string    body    Keystore certificate. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].kafka_security_config.key_store_key_name
    optional    string    body    Keystore certificate name. This parameter is mandatory when two-way SSL authentication is enabled.
  --jobs.[N].kafka_security_config.key_store_password
    optional    string    body    Keystore certificate password. This parameter is mandatory when a password is set for the certificate. Kafka field: ssl.keystore.password.
  --jobs.[N].kafka_security_config.sasl_mechanism
    optional    string    body    SASL mechanism used for client connection. The corresponding Kafka field is sasl.mechanism. The values are as follows:
    - GSSAPI
    - PLAIN
    - SCRAM-SHA-256
    - SCRAM-SHA-512
  --jobs.[N].kafka_security_config.set_private_key_password
    optional    boolean    body    Whether to set the keystore private key password. The default value is false.
  --jobs.[N].kafka_security_config.trust_store_key
    optional    string    body    Value of the security certificate after Base64 transcoding. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].kafka_security_config.trust_store_key_name
    optional    string    body    Certificate name. This parameter is mandatory when the security protocol is set to SSL or SASL_SSL.
  --jobs.[N].kafka_security_config.trust_store_password
    optional    string    body    Certificate password. This parameter is mandatory when a password is set for the certificate.
  --jobs.[N].kafka_security_config.type
    optional    string    body    Security protocol. This parameter is mandatory for security authentication. The corresponding Kafka field is security.protocol.
    - PLAINTEXT: No security authentication mode is available. You only need to enter an IP address and a port number.
    - SASL_PLAINTEXT: The SASL mechanism is used to connect to Kafka, and you need to configure SASL parameters.
    - SSL: The SSL encryption is used to connect to Kafka, and you need to configure SSL parameters.
    - SASL_SSL: The SASL and SSL encryption authentication modes are used. You need to configure SSL and SASL parameters.
  --jobs.[N].project_id
    optional    string    body    ProjectId of the region where the user is located.
  --jobs.[N].region
    optional    string    body    The region where the RDS instance is located. This parameter is mandatory when the RDS database is used.
  --jobs.[N].ssl_cert_check_sum
    optional    string    body    Checksum value of the SSL certificate content, which is the value after the certificate is encrypted using SHA256. This parameter is mandatory for secure connection of the source database.
  --jobs.[N].ssl_cert_key
    optional    string    body    SSL certificate content, which is encrypted using Base64. This parameter is mandatory for the secure connection of the source database.
  --jobs.[N].ssl_cert_name
    optional    string    body    SSL certificate name. This parameter is mandatory for the secure connection of the source database.
  --jobs.[N].ssl_cert_password
    optional    string    body    SSL certificate password. The certificate file name extension is .p12 and requires a password.
  --jobs.[N].ssl_link
    optional    boolean    body    Whether SSL is enabled.
  --jobs.[N].subnet_id
    optional    string    body    Subnet ID. This parameter is mandatory when the database is RDS.
  --jobs.[N].vpc_id
    optional    string    body    VPC ID. This parameter is mandatory when the RDS database is used.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchValidateConnections/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchValidateConnections/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {
        "customized_dns": {
          "dns_ip": "string",
          "is_set_dns": true,
          "set_dns_action": "add"
        },
        "db_name": "string",
        "db_password": "string",
        "db_port": 0,
        "db_type": "mysql",
        "db_user": "string",
        "end_point_type": "so",
        "id": "string",
        "inst_id": "string",
        "ip": "string",
        "kafka_security_config": {
          "delegation_tokens": true,
          "enable_key_store": true,
          "endpoint_algorithm": "string",
          "key_password": "string",
          "key_store_key": "string",
          "key_store_key_name": "string",
          "key_store_password": "string",
          "sasl_mechanism": "string",
          "set_private_key_password": true,
          "trust_store_key": "string",
          "trust_store_key_name": "string",
          "trust_store_password": "string",
          "type": "PLAINTEXT"
        },
        "net_type": "vpn",
        "project_id": "string",
        "region": "string",
        "ssl_cert_check_sum": "string",
        "ssl_cert_key": "string",
        "ssl_cert_name": "string",
        "ssl_cert_password": "string",
        "ssl_link": true,
        "subnet_id": "string",
        "vpc_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchValidateConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].id
    string    Task ID.
  results.[N].status
    string    Test result.
    - true: success
    - false: failure
  results.[N].error_code
    string    Error code.
  results.[N].error_msg
    string    Error message.
  results.[N].success
    boolean    Whether the operation succeeded.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success",
      "success": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
