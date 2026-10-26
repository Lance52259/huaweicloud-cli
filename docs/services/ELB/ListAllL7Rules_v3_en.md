# ListAllL7Rules

This API is used to query the forwarding rules under a project.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/l7policies/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --compare_type
    optional    array<string>    query    **Definition**: Specifies how requests are matched. 
    Multiple values can be used for query in the format of *compare_type=xxx&compare_type=xxx*.
    
    **Constraints**: N/A
    
    **Range**: 
    + **EQUAL_TO**: exact match.
    + **REGEX**: regular expression match
    + **STARTS_WITH**: prefix match
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:l7policies:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:l7policies:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the forwarding rule ID.
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --invert
    optional    boolean    query    **Definition**: Specifies whether reverse matching is supported. 
    Note: The value must be **false**. This parameter can be updated but will not take effect.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --key
    optional    array<string>    query    **Definition**: Specifies the key of the match content that is used to identify the forwarding rule.
    Multiple keys can be used for query in the format of *key=xxx&key=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7policy_id
    optional    array<string>    query    **Definition**: Specifies the Layer 7 forwarding policy ID.
    Multiple IDs can be used for query in the format of *l7policy_id=xxx&l7policy_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --provisioning_status
    optional    array<string>    query    **Definition**: Specifies the provisioning status of the forwarding rule. 
    Multiple provisioning statuses can be used for query in the format of *provisioning_status=xxx&provisioning_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**: The value can only be **ACTIVE**, indicating that the forwarding rule is provisioned successfully.
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the match type.
    
    Multiple types can be used for query in the format of *type=xxx&type=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    
    **Default value**: N/A
  --value
    optional    array<string>    query    **Definition**: Specifies the value of the match content.
    Multiple values can be used for query in the format of *value=xxx&value=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListAllL7Rules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListAllL7Rules/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "compare_type": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "invert": true,
    "key": [
      "value1"
    ],
    "l7policy_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "provisioning_status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "value": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListAllL7Rules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  rules.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the forwarding rule.
    
    **Range**: The value can only be **true**.
    
    This parameter is unsupported. Please do not use it.
  rules.[N].compare_type
    string    **Definition**: Specifies how requests are matched with the forwarding rule.
    
    **Range**: If **type** is set to **HOST_NAME**, this parameter can only be set to **EQUAL_TO**. If **type** is set to **PATH**, the value can be **REGEX**, **STARTS_WITH**, or **EQUAL_TO**.
  rules.[N].key
    string    **Definition**: Specifies the key of the match content.
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hcso_dt)
  rules.[N].project_id
    string    **Definition**: Specifies the ID of the project where the forwarding rule is used.
    
    **Range**: N/A
  rules.[N].type
    string    **Definition**: Specifies the forwarding rule type.
    
    **Range**:
    - **HOST_NAME**: A domain name will be used for matching.
    - **PATH**: A URL will be used for matching.
    - **METHOD**: A request method will be used for matching.
    - **HEADER**: A request header will be used for matching.
    - **QUERY_STRING**: A query string will be used for matching.
    - **SOURCE_IP**: A source IP address will be used for matching.
    - **COOKIE**: A cookie will be used for matching.
  rules.[N].value
    string    **Definition**: Specifies the value of the match item.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, the value can contain letters, digits, hyphens (-), periods (.), and asterisks (\*), and must start with a letter, digit, or asterisk (\*). If you want to use a wildcard domain name, enter an asterisk (\*) as the leftmost label of the domain name.
    
    - If **type** is set to **PATH** and **compare_type** to **STARTS_WITH** or **EQUAL_TO**, the value must start with a slash (/) and can contain only letters, digits, and special characters: _~';@^-%#&$.*+?,=!:|\\/()\[\]{}
    
    - If **type** is set to **METHOD**, **SOURCE_IP**, **HEADER**, or **QUERY_STRING**, this parameter will not take effect, and **conditions** will be used to specify the key and value.
  rules.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the forwarding rule. This parameter is invalid. The default value is **ACTIVE**.
    
    **Range**:
    - **ACTIVE**: effective
    - **PENDING_CREATE**: creating
    - **ERROR**: incorrect configurations
  rules.[N].invert
    boolean    **Definition**: Specifies whether reverse matching is supported.
    
    **Range**: N/A
  rules.[N].id
    string    **Definition**: Specifies the forwarding rule ID.
    
    **Range**: N/A
  rules.[N].conditions.[N].key
    string    **Definition**: Specifies the key of match item.
    
    **Constraints**: All keys in the conditions list in the same rule must be the same.
    
    **Range**:
    - If **type** is set to **HOST_NAME**, **PATH**, **METHOD**, or **SOURCE_IP**, this parameter is an empty string.
    - If **type** is set to **HEADER**, **key** indicates the name of the request header, and **value** indicates the value of the request and response header. Each key can contain 1 to 40 characters, including letters, digits, hyphens (-), and underscores (_).
    - If **type** is set to **QUERY_STRING**, **key** indicates the name of the query parameter, and **value** indicates the value of the query parameter. The key is case sensitive and can contain 1 to 128 characters. Spaces, square brackets ([ ]), curly brackets ({ }), angle brackets (< >), backslashes (\), double quotation marks (" "), pound signs (#), ampersands (&), vertical bars (|), percent signs (%), and tildes (~) are not allowed.
    
    **Default value**: N/A
  rules.[N].conditions.[N].value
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
  rules.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  rules.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7"
  },
  "request_id": "ae4dbd7d-9271-4040-98b6-3bfe45bb15ee",
  "rules": [
    {
      "admin_state_up": true,
      "compare_type": "STARTS_WITH",
      "id": "84f4fcae-9c15-4e19-a99f-72c0b08fd3d7",
      "invert": false,
      "key": null,
      "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "provisioning_status": "ACTIVE",
      "type": "PATH",
      "value": "/ccc.html"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
