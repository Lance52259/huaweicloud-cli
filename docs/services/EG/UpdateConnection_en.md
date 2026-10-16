# UpdateConnection

This API is used to update a connection.

- Service: EG (EG)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/connections/{{connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    ID of the connection.
  --description
    optional    string    body    Description of the connection.
```

## Examples

```bash
hcloud EG UpdateConnection --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event source.
  name
    string    Name of the connection. The value must be unique under a tenant. Only lowercase letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot be default.
  description
    string    Description of the connection.
  status
    string    Status of the connection.
  error_info.error_code
    string    Error code.
  error_info.error_detail
    string    Error details.
  error_info.error_msg
    string    Error message.
  vpc_id
    string    ID of the VPC to be connected.
  subnet_id
    string    ID of the subnet to be connected.
  agency
    string    Name of the user agency used by the target private network connection.
  flavor.name
    string    Flavor name.
  flavor.concurrency_type
    string    Concurrent flavor type.
  flavor.concurrency
    integer    Number of concurrent requests.
  flavor.bandwidth_type
    string    Bandwidth type.
  type
    string    Connection type, which can be webhook (HTTP connection) or kafka (Huawei Cloud Kafka instance).
  kafka_detail.instance_id
    string    Kafka instance ID.
  kafka_detail.addr
    string    Kafka connection address.
  kafka_detail.security_protocol
    string    Security protocol.
  kafka_detail.enable_sasl_ssl
    boolean    Whether SASL_SSL is enabled for the Kafka instance.
  kafka_detail.user_name
    string    Username of the Kafka instance. This parameter is mandatory when SASL_SSL is enabled for the instance.
  kafka_detail.password
    string    Password of the Kafka instance. This parameter is mandatory when SASL_SSL is enabled for the instance.
  kafka_detail.acks
    string    Number of acknowledgments that the producer requires the server to return before considering a request complete. This controls the durability of records that are sent. Supported options:
    0: The producer will not wait for any acknowledgment from the server at all. The record will be immediately added to the socket buffer and considered sent. No guarantee can be made that the server has received the record, and the retries configuration will not take effect (as the client generally does not know of any failures). The offset given back for each record will always be set to -1.
    1: The leader will write the record to its local log but will respond without waiting until receiving full acknowledgement from all followers. If the leader fails immediately after acknowledging the record but before the followers have replicated it, the record will be lost.
    all: The leader will wait for the full set of replicas to acknowledge the record. This is the strongest available guarantee because the record will not be lost even if there is just one replica that works. min.insync.replicas specifies the minimum number of replicas that must acknowledge a write for the write to be considered successful.
  created_time
    string    UTC time when the connection is created.
  updated_time
    string    UTC time when the connection is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agency": "EG_TRUST",
  "created_time": "2021-12-09 09:00:00",
  "description": "",
  "error_info": {
    "error_code": "EGS.00511000",
    "error_detail": "unknown",
    "error_msg": "internal server error, unknown"
  },
  "flavor": {
    "bandwidth_type": "exclusive",
    "concurrency": 500,
    "concurrency_type": "exclusive",
    "name": "default"
  },
  "id": "90e0b962-c6c1-438c-ba8a-3024fe592bda",
  "kafka_detail": {
    "acks": "1",
    "addr": "192.168.0.58:9093,192.168.0.210:9093,192.168.0.203:9093",
    "enable_sasl_ssl": false,
    "instance_id": "8516d278-268a-4a8b-8766-9bf9b3302f43",
    "password": "pwd",
    "security_protocol": "PLAINTEXT",
    "user_name": "kafka"
  },
  "name": "private-link",
  "status": "CREATING",
  "subnet_id": "bf14153e-5fec-67d6-b89d-5409b52c0op8",
  "type": "WEBHOOK",
  "updated_time": "2021-12-09 09:00:00",
  "vpc_id": "ac14144e-8fec-53d6-bdfd-8f09b52c09iu"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
