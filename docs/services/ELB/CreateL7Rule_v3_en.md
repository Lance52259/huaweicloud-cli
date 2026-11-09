# CreateL7Rule

This API is used to add a forwarding rule.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    **Definition**: Specifies the forwarding policy ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --rule.compare_type
    required    string    body    **Definition**: Specifies how requests are matched with the forwarding rule.
    
    **Constraints**:
    - If **type** is set to **HOST_NAME**, the value can only be **EQUAL_TO**, and asterisks (*) can be used as wildcard characters.
    - If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
    - If **type** is set to **METHOD** or **SOURCE_IP**, the value can only be **EQUAL_TO**.
    - If **type** is set to **HEADER** or **QUERY_STRING**, the value can only be **EQUAL_TO**. Asterisks (*) and question marks (?) can be used as wildcard characters.
    
    **Range**:
    - **EQUAL_TO**: exact match
    - **REGEX**: regular expression match
    - **STARTS_WITH**: prefix match
    
    **Default value**: N/A
  --rule.type
    required    string    body    **Definition**: Specifies the forwarding rule type.
    
    **Constraints**:
    If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, only one forwarding rule can be created for each type. If **type** is set to **HEADER** and **QUERY_STRING**, multiple forwarding rules can be created for each type.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    - **METHOD**: A request method will be used for matching.
    - **HEADER**: A request header will be used for matching.
    - **QUERY_STRING**: A query string will be used for matching.
    - **SOURCE_IP**: A source IP address will be used for matching.
    - **COOKIE**: A cookie will be used for matching.
    [Only**HOST_NAME** and **PATH** are supported.](tag:hcso_dt)
    
    **Default value**: N/A
  --rule.value
    required    string    body    **Definition**: Specifies the value of the match item. For example, if a domain name is used for matching, **value** is the domain name.
    
    **Constraints**: This parameter takes effect only when **conditions** is left blank.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, the value can contain letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH** and **compare_type** to **STARTS_WITH** or **EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **METHOD**, **SOURCE_IP**, **HEADER**, or **QUERY_STRING**, this parameter will not take effect, and **conditions** will be used to specify the key and value.
    
    **Default value**: N/A
  --rule.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Constraints**: The value can only be **true**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --rule.conditions.[N].key
    optional    string    body    **Definition**: Specifies the key of match item.
    
    **Constraints**: All keys in the conditions list in the same rule must be the same.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, this parameter is an empty string.
    - If **type** is set to **HEADER**, **key** indicates the name of the request header, and **value** indicates the value of the request and response header. Each key can contain 1 to 40 characters, including letters, digits, hyphens (-), and underscores (_).
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The key is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed.
    
    **Default value**: N/A
  --rule.conditions.[N].value
    optional    string    body    **Definition**: Specifies the value of the match item.
    
    **Constraints**:
    - The key of each condition in a forwarding rule must be the same.
    - The value of each condition in a forwarding rule must be unique.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **key** is always an empty string and **value** indicates the domain name. Each value can contain 1 to 128 characters, including letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH**, **key** is always an empty string and **value** indicates the request path, which can contain 1 to 128 characters. If **compare_type** is set to **STARTS_WITH** or **EQUAL_TO** for a forwarding rule, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **HEADER**, **key** indicates the name of the HTTP header parameter, and **value** indicates the value of the request header parameter. The value can contain 1 to 128 characters. Asterisks (*) and question marks (?) are allowed, but spaces and double quotation marks are not allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The value is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed. Asterisks (*) and question marks (?) are allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **METHOD**, **key** is always an empty string and **value** indicates the HTTP method. The value can be **GET**, **PUT**, **POST**, **DELETE**, **PATCH**, **HEAD**, or **OPTIONS**.
    - If **type** is set to **SOURCE_IP**, **key** is always an empty string and **value** indicates the source IP address of the request. The value is an IPv4 or IPv6 CIDR block, for example, 192.168.0.2/32 or 2049::49/64.
    **Default value**: N/A
  --rule.invert
    optional    boolean    body    **Definition**: Specifies whether reverse matching is supported.
    
    **Constraints**: N/A
    
    **Range**: **true** or **false**
    
    **Default value**: **false**
    
    This parameter is unsupported. Please do not use it.
  --rule.key
    optional    string    body    **Definition**: Specifies the key of the match item. For example, if an HTTP header is used for matching, **key** is the name of the HTTP header parameter.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    This parameter is unsupported. Please do not use it.
  --rule.project_id
    optional    string    body    **Definition**: Specifies the ID of the project where the forwarding rule is used.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateL7Rule/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateL7Rule/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rule": {
      "admin_state_up": true,
      "compare_type": "string",
      "conditions": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "invert": true,
      "key": "string",
      "project_id": "string",
      "type": "string",
      "value": "string"
    }
  },
  "path": {
    "l7policy_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateL7Rule/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  rule.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Range**: The value can only be **true**.
    
    This parameter is unsupported. Please do not use it.
  rule.compare_type
    string    **Definition**: Specifies how requests are matched with the forwarding rule.
    
    **Range**: If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  rule.key
    string    **Definition**: Specifies the key of the match content.
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  rule.project_id
    string    **Definition**: Specifies the ID of the project where the forwarding rule is used.
    
    **Range**: N/A
  rule.type
    string    **Definition**: Specifies the forwarding rule type.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    - **METHOD**: A request method will be used for matching.
    - **HEADER**: A request header will be used for matching.
    - **QUERY_STRING**: A query string will be used for matching.
    - **SOURCE_IP**: A source IP address will be used for matching.
    - **COOKIE**: A cookie will be used for matching.
  rule.value
    string    **Definition**: Specifies the value of the match item.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, the value can contain letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    
    - If **type** is set to **PATH** and **compare_type** to **STARTS_WITH** or **EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    
    - If **type** is set to **METHOD**, **SOURCE_IP**, **HEADER**, or **QUERY_STRING**, this parameter will not take effect, and **conditions** will be used to specify the key and value.
  rule.provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding rule. This parameter is invalid. The default value is **ACTIVE**.
    
    **Range**:
    - **ACTIVE**: effective
    - **PENDING_CREATE**: creating
    - **ERROR**: incorrect configurations
  rule.invert
    boolean    **Definition**: Specifies whether reverse matching is supported.
    
    **Range**: N/A
  rule.id
    string    **Definition**: Specifies the forwarding rule ID.
    
    **Range**: N/A
  rule.conditions.[N].key
    string    **Definition**: Specifies the key of match item.
    
    **Constraints**: All keys in the conditions list in the same rule must be the same.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, this parameter is an empty string.
    - If **type** is set to **HEADER**, **key** indicates the name of the request header, and **value** indicates the value of the request and response header. Each key can contain 1 to 40 characters, including letters, digits, hyphens (-), and underscores (_).
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The key is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed.
    
    **Default value**: N/A
  rule.conditions.[N].value
    string    **Definition**: Specifies the value of the match item.
    
    **Constraints**: The value of each condition in a forwarding rule must be unique.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **key** is always an empty string and **value** indicates the domain name. Each value can contain 1 to 128 characters, including letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    - If **type** is set to **PATH**, **key** is always an empty string and **value** indicates the request path, which can contain 1 to 128 characters. If **compare_type** is set to **STARTS_WITH** or **EQUAL_TO** for a forwarding rule, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    - If **type** is set to **HEADER**, **key** indicates the name of the HTTP header parameter, and **value** indicates the value of the request header parameter. The value can contain 1 to 128 characters. Asterisks (*) and question marks (?) are allowed, but spaces and double quotation marks are not allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The value is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed. Asterisks (*) and question marks (?) are allowed. An asterisk can match zero or more characters, and a question mark can match one character.
    - If **type** is set to **METHOD**, **key** is always an empty string and **value** indicates the HTTP method. The value can be **GET**, **PUT**, **POST**, **DELETE**, **PATCH**, **HEAD**, or **OPTIONS**.
    
    - If **type** is set to **SOURCE_IP**, **key** is always an empty string and **value** indicates the source IP address of the request. The value is an IPv4 or IPv6 CIDR block, for example, 192.168.0.2/32 or 2049::49/64.
    
    **Default value**: N/A
  rule.created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  rule.updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "3639f1b7-f04b-496e-9218-ec5a9e493f69",
  "rule": {
    "admin_state_up": true,
    "compare_type": "EQUAL_TO",
    "id": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7",
    "invert": false,
    "key": null,
    "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "provisioning_status": "ACTIVE",
    "type": "PATH",
    "value": "/bbb.html"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
