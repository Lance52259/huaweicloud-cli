# ShowInstanceExtendProductInfo

This API is used to query the product information for modifying instance specifications.

RabbitMQ instance specifications can be increased only by increasing the number of nodes.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/extend`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --engine
    required    string    query    Message engine, which is **rabbitmq**.
  --type
    required    string    query    Type of a product.
      - **advanced**: DMS for Kafka, RocketMQ, and RabbitMQ
```

## Examples

```bash
hcloud RabbitMQ ShowInstanceExtendProductInfo --cli-profile=profileName --project_id=value --instance_id=value --engine=value --type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hourly.[N].name
    string    Name of the message engine, which is **rabbitmq**.
  hourly.[N].version
    string    Version of the message engine. Currently, version 3.8.35 is supported.
  hourly.[N].values.[N].detail.[N].storage
    string    Message storage space.
  hourly.[N].values.[N].detail.[N].product_id
    string    Product ID.
  hourly.[N].values.[N].detail.[N].spec_code
    string    Specification ID.
  hourly.[N].values.[N].detail.[N].io.[N].io_type
    string    I/O type.
  hourly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    I/O specifications.
  hourly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    List of AZs where there are available I/O resources.
  hourly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    List of AZs where I/O resources are sold out.
  hourly.[N].values.[N].detail.[N].io.[N].volume_type
    string    Disk type.
  hourly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].detail.[N].ecs_flavor_id
    string    Flavors of the corresponding ECS.
  hourly.[N].values.[N].detail.[N].arch_type
    string    Instance architecture type. Currently, only x86 is supported.
  hourly.[N].values.[N].name
    string    Instance type.
  hourly.[N].values.[N].unavailable_zones.[N]
    array<string>    AZ code.
  hourly.[N].values.[N].available_zones.[N]
    array<string>    AZ code.
  monthly.[N].name
    string    Name of the message engine, which is **rabbitmq**.
  monthly.[N].version
    string    Version of the message engine. Currently, version 3.8.35 is supported.
  monthly.[N].values.[N].detail.[N].storage
    string    Message storage space.
  monthly.[N].values.[N].detail.[N].product_id
    string    Product ID.
  monthly.[N].values.[N].detail.[N].spec_code
    string    Specification ID.
  monthly.[N].values.[N].detail.[N].io.[N].io_type
    string    I/O type.
  monthly.[N].values.[N].detail.[N].io.[N].storage_spec_code
    string    I/O specifications.
  monthly.[N].values.[N].detail.[N].io.[N].available_zones.[N]
    array<string>    List of AZs where there are available I/O resources.
  monthly.[N].values.[N].detail.[N].io.[N].unavailable_zones.[N]
    array<string>    List of AZs where I/O resources are sold out.
  monthly.[N].values.[N].detail.[N].io.[N].volume_type
    string    Disk type.
  monthly.[N].values.[N].detail.[N].unavailable_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].detail.[N].available_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].detail.[N].ecs_flavor_id
    string    Flavors of the corresponding ECS.
  monthly.[N].values.[N].detail.[N].arch_type
    string    Instance architecture type. Currently, only x86 is supported.
  monthly.[N].values.[N].name
    string    Instance type.
  monthly.[N].values.[N].unavailable_zones.[N]
    array<string>    AZ code.
  monthly.[N].values.[N].available_zones.[N]
    array<string>    AZ code.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hourly": [
    {
      "name": "string",
      "values": [
        {
          "available_zones": [
            "string"
          ],
          "detail": [
            {
              "arch_type": "string",
              "available_zones": [
                "string"
              ],
              "ecs_flavor_id": "string",
              "io": [
                {
                  "available_zones": [
                    "string"
                  ],
                  "io_type": "string",
                  "storage_spec_code": "string",
                  "unavailable_zones": [
                    "string"
                  ],
                  "volume_type": "string"
                }
              ],
              "product_id": "string",
              "spec_code": "string",
              "storage": "string",
              "unavailable_zones": [
                "string"
              ]
            }
          ],
          "name": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "version": "string"
    }
  ],
  "monthly": [
    {
      "name": "string",
      "values": [
        {
          "available_zones": [
            "string"
          ],
          "detail": [
            {
              "arch_type": "string",
              "available_zones": [
                "string"
              ],
              "ecs_flavor_id": "string",
              "io": [
                {
                  "available_zones": [
                    "string"
                  ],
                  "io_type": "string",
                  "storage_spec_code": "string",
                  "unavailable_zones": [
                    "string"
                  ],
                  "volume_type": "string"
                }
              ],
              "product_id": "string",
              "spec_code": "string",
              "storage": "string",
              "unavailable_zones": [
                "string"
              ]
            }
          ],
          "name": "string",
          "unavailable_zones": [
            "string"
          ]
        }
      ],
      "version": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
