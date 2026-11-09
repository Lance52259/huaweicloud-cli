# CloneListener

This API is used to copy a listener from a load balancer to another in the same VPC. 
Note the following when copying a listener:
- You can only copy a listener from a load balancer to another in the same VPC.
- Listeners of gateway load balancers cannot be copied, and listeners of other types of load balancers cannot be copied to gateway load balancers.
- You can only copy a listener from a load balancer to another of the same type.
- The original listener cannot have more than 1,000 backend servers and 100 forwarding policies.
- The source and destination load balancers cannot be frozen or migrated.
- If **quic_config** of the original listener is configured, **quic_config** of the new listener will be null.
- If a redirection is configured for the original listener, this forwarding policy will not be copied.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/listeners/{{listener_id}}/clone`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --listener_id
    required    string    path    **Definition**: Specifies the ID of the listener to be copied.
    
    **Constraints**: N/A
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
  --target_listener_params.[N].loadbalancer_id
    required    string    body    **Definition**: Specifies the ID of the load balancer to which the new listener is copied.
    **Constraints**:
    - Listeners cannot be copied to gateway load balancers.
    - The destination load balancer must support the protocol of the original listener. If the original listener uses HTTP or HTTPS, the destination load balancer must be an application load balancer. If the original listener uses TCP, UDP, or TLS, the destination load balancer must be a network load balancer.
    - Listeners of shared load balancers can be copied to shared load balancers, and those of dedicated load balancers can be copied to dedicated load balancers.
    - If IP as a Backend is enabled for the source load balancer, it must also be enabled for the destination load balancer.
    - If the original listener uses TLS, the destination load balancer must support TLS listeners.
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    **Default value**: N/A
  --target_listener_params.[N].name
    optional    string    body    **Definition**: Specifies the name of the new listener.
    **Constraints**: N/A
    **Range**: The value can contain 0 to 255 characters. If an empty string is specified, the default value is used.
    **Default value**: original listener name-copy
  --target_listener_params.[N].port_ranges.[N].end_port
    optional    integer    body    **Definition**: Specifies the end port number. 
    
    **Constraints**: The value must be greater than or equal to the start port number.
    
    **Range**: 1-65535
    
    **Default value**: N/A
  --target_listener_params.[N].port_ranges.[N].start_port
    optional    integer    body    **Definition**: Specifies the start port number.
    
    **Constraints**: N/A
    
    **Range**: 1-65535
    
    **Default value**: N/A
  --target_listener_params.[N].protocol_port
    optional    integer    body    **Definition**: Specifies the port used by the new listener.
    **Constraints**:
    - The port cannot be the same as that of any existing listener on the destination load balancer.
    - If this parameter is set to **0**, **port_ranges** is required.
    - The port of HTTP and TERMINATED_HTTPS listeners added to a shared load balancer cannot be 21.
    **Range**: 0 to 65535
    **Default value**: N/A
  --target_listener_params.[N].reuse_pool
    optional    boolean    body    **Definition**: Specifies whether to reuse or copy the backend server groups and backend servers of the original listener.
    - Reuse: The destination load balancer directly uses the backend server group of the original listener.
    - Copy: New backend server groups with the same settings as those of the original listener will be created and associated with the destination load balancer.
    **Constraints**:
    - If this parameter is set to **true**, the backend server groups of the original listener must be associated with multiple instances.
    - This parameter is available only for copying a listener from a dedicated load balancer to another in the same VPC.
    **Range**:
    - **true**: The backend server groups of the original listener will be used.
    - **false**: New backend server groups with the same settings as those of the original listener will be created and associated with the destination load balancer.
    **Default value**: **false**
  --target_listener_params.[N].subnet_mapping_list.[N].dst_subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the subnet in the VPC where the new listener's backend servers are running.
    
    **Constraints**: The VPC subnet ID must exist and must have the same CIDR block as that defined by **subnet_cidr_id**.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
  --target_listener_params.[N].subnet_mapping_list.[N].subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the subnet in the VPC where the original listener's backend servers are running.
    
    **Constraints**: N/A
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CloneListener/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CloneListener/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "target_listener_params": [
      {
        "loadbalancer_id": "string",
        "name": "listener_TCP_80-copy",
        "port_ranges": [
          {
            "end_port": 0,
            "start_port": 0
          }
        ],
        "protocol_port": 80,
        "reuse_pool": false,
        "subnet_mapping_list": [
          {
            "dst_subnet_cidr_id": "00fb0ddb-30ba-4917-997d-50ab9e18225c",
            "subnet_cidr_id": "c1a7fe37-6587-4b14-927e-a848d2ea8c28"
          }
        ]
      }
    ]
  },
  "path": {
    "listener_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CloneListener/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  listener_list.[N].id
    string    **Definition**: Specifies the ID of the new listener.
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
  listener_list.[N].loadbalancer_id
    string    **Definition**: Specifies the ID of the destination load balancer.
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
  listener_list.[N].protocol_port
    integer    **Definition**: Specifies the port used by the new listener.
    **Range**: 1 to 65535
  listener_list.[N].port_ranges.[N].start_port
    integer    **Definition**: Specifies the start port.
    **Range**: 1 to 65535
  listener_list.[N].port_ranges.[N].end_port
    integer    **Definition**: Specifies the end port.
    **Range**: 1 to 65535
  request_id
    string    **Definition**: Specifies the request ID.
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  job_id
    string    **Definition**: Specifies the ID of the listener copy task. You can query the task details by calling the API (GET /v3/{project_id}/elb/jobs/{job_id}).
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "aa132002-c0a8-473b-82b4-69fd2d6f87d2",
  "listener_list": [
    {
      "id": "81fdfab0-35c0-476e-96df-e00797076843",
      "loadbalancer_id": "fb624475-734a-470a-85ed-bd8828bae924",
      "port_ranges": null,
      "protocol_port": 425
    }
  ],
  "request_id": "11750ade-148f-4498-bd7a-e07190a1f5fe"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
