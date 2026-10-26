# ListRaspEvents

This API is used to query the application protection event list. It retrieves the protection event information, including the alarm severity, server name, alarm name, alarm time, attack source IP address, and attack source URL.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    **Definition**
    End time of the query period, in milliseconds.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
  --start_time
    required    integer    query    **Definition**
    Start time (Unix timestamp) for querying application protection events. This parameter is used together with **end_time** to filter events in a specified period.
    **Time Format**
    Unix timestamp (accurate to millisecond. For example, 1736414463000 indicates 2024-12-10 10:41:03.)
    **Constraints**
    It must be earlier than **end_time**. Otherwise, no result will be returned. The timestamp must be a valid time (from 1970-01-01 00:00:00 to now).
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
    **Default Value**
    None
  --app_type
    optional    string    query    **Definition**
    Application type of the application protection, which is used to filter the protection events of a specified application type.
    **Constraints**
    Currently, only the Java type is supported. If other values are transferred, a null result will be returned. The value is case-sensitive.
    **Range**
    - **java**: Java application protection events
    **Default Value**
    None. (Query the events of all supported application types.)
  --attack_tag
    optional    string    query    **Definition**
    Attack type ID of an application protection event, which is used to filter events of a specified attack type.
    **Constraints**
    The value is case sensitive and must be in the specified format. Otherwise, an empty result will be returned.
    **Range**
    - **Attack Success**: successful attack
    - **Attack Attempt**: attack attempt
    - **Attack Blocked**: attack blocked
    - **Abnormal Behavior**: abnormal behavior
    - **Collapsible Host**: server compromised
    - **System Vulnerability**: system vulnerability
    **Default Value**
    None
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_id
    optional    string    query    **Definition**
    Unique ID of a server.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --protect_status
    optional    string    query    **Definition**
    Whether application protection is enabled. It is used to filter events in a specified protection status.
    **Constraints**
    The value is case-sensitive and must be within the specified range. Otherwise, a null result will be returned.
    **Range**
    - **closed**: Protection is disabled.
    - **opened**: Protection is enabled.
    **Default Value**
    None. (Query events in all protection statuses.)
  --severity
    optional    string    query    **Definition**
    Alarm severity of an application protection event. It is used to filter events of a specified severity.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **Security**: information
    - **Low**
    - **Medium**
    - **High**
    - **Critical**
    **Default Value**
    None
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRaspEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRaspEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_type": "value",
    "attack_tag": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "host_id": "value",
    "limit": 1,
    "offset": 1,
    "protect_status": "value",
    "severity": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRaspEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number of application protection events that meet all filter criteria, which is used to calculate the total number of pages.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].host_name
    string    **Definition**
    Name of the cloud server where an application protection event belongs. It is used to identify the event source server.
    **Range**
    The value contains 1 to 64 characters. It can contain letters, numbers, hyphens (-), and underscores (_), and must comply with the Huawei Cloud ECS naming rules.
  data_list.[N].private_ip
    string    **Definition**
    Private IP address of the cloud server where an application protection event occurred. It is used to determine the network location of the event source server.
    **Range**
    A string in IPv4 format (for example, 192.168.0.97). Multiple private IP addresses can be separated by commas (,).
  data_list.[N].alarm_time
    integer    **Definition**
    Time when the application protection event occurred, in Unix timestamp (in milliseconds).
    **Time Format**
    It can be converted to the YYYY-MM-DD HH:MM:SS format. (For example, 1736414463000 can be converted to 2024-12-10 10:41:03).
    **Range**
    Unix timestamp (in milliseconds). The value ranges from 0 to the current system timestamp.
  data_list.[N].event_name
    string    **Definition**
    Name of an application protection event, which identifies the attack type of the event (for example, ExpressionInject indicates expression injection attacks).
    **Range**
    The value contains 1 to 128 characters, including letters, numbers, and underscores (_). It is a predefined attack type ID.
  data_list.[N].severity
    string    **Definition**
    Alarm severity of an application protection event. It is used to filter events of a specified severity.
    **Constraints**
    The value must be within the specified range. Otherwise, an empty result will be returned.
    **Range**
    - **Security**: information
    - **Low**
    - **Medium**
    - **High**
    - **Critical**
    **Default Value**
    None
  data_list.[N].req_src_ip
    string    **Definition**
    Source IP address of the attack, which can be a public or private IP address, used to locate the attack source.
    **Range**
    A string in IPv4 or IPv6 format. It can be a single IP address or an IP address segment (for example, 127.0.0.1 or 2001:db8::1).
  data_list.[N].app_stack
    string    **Definition**
    Call stack information of an application when an application protection event occurs, which is used to locate the vulnerability triggering point.
    **Range**
    The value can contain 0 to 4,096 characters, including letters, numbers, and common stack information characters. If the value is empty, no stack data is available.
  data_list.[N].attack_input_name
    string    **Definition**
    Name of an additional field (such as a request header field or form field) in an attack request, which is used to identify the incoming field of the attack payload.
    **Range**
    The value can contain 0 to 256 characters, including letters, numbers, and common characters in HTTP request fields. If this parameter is left blank, it indicates there are no related fields.
  data_list.[N].attack_input_value
    string    **Definition**
    Malicious payload data (such as injection scripts and malicious commands) contained in an attack request, which is used to analyze attack methods.
    **Range**
    The value can contain 0 to 2,048 characters, including letters, numbers, and special characters. If the value is empty, no malicious payload is available.
  data_list.[N].query_string
    string    **Definition**
    Query string of an attack request URL (parameters after the question mark [?]), which is used to analyze the parameter transfer mode of the attack request.
    **Range**
    The value can contain 0 to 1024 characters. It can contain characters after URL encoding. If the value is empty, no query string is available.
  data_list.[N].req_headers
    string    **Definition**
    HTTP request header information of an attack request. It is stored in JSON format and contains fields such as **User-Agent** and **Host**.
    **Range**
    The value can contain 0 to 4096 characters. It is a JSON string. The field name and value support common HTTP header characters. If the value is empty, no request header information is available.
  data_list.[N].req_method
    string    **Definition**
    HTTP method (such as GET and POST) used by an attack request, which is used to analyze the request type of the attack.
    **Range**
    The value is a string of 3 to 10 characters. Standard HTTP methods (GET, POST, PUT, and DELETE) are supported. The value is case sensitive.
  data_list.[N].req_params
    string    **Definition**
    Request body parameter of an attack request (for example, form data of a POST request), which is used to analyze the transferred parameters of the attack.
    **Range**
    The value can contain 0 to 2,048 characters, including form or JSON code characters. If the value is empty, no request body parameter is available.
  data_list.[N].req_path
    string    **Definition**
    URL path (excluding the query string) of an attack request, which is used to locate the target interface of the attack.
    **Range**
    The value can contain 0 to 512 characters, including URL path characters, such as slashes (/), letters, numbers, hyphens (-), and underscores (_). If this parameter is left blank, the root path is used.
  data_list.[N].req_protocol
    string    **Definition**
    HTTP protocol version (such as HTTP/1.1) used by an attack request, which is used to analyze the protocol environment of the attack.
    **Range**
    The value is a string of 5 to 10 characters. Standard protocol versions such as HTTP/1.0, HTTP/1.1, and HTTP/2 are supported.
  data_list.[N].req_url
    string    **Definition**
    Complete URL of an attack request (including the protocol, server, path, and query string), which is used to reconstruct the attack request.
    **Range**
    The value is a string of 0 to 1024 characters and must comply with the URL format specifications. If the value is empty, no complete URL information is available.
  data_list.[N].attack_tag
    string    **Definition**
    Attack type ID of an application protection event, which corresponds to the attack ID of the request parameter (using lowercase letters and underscores).
    **Range**
    - **Attack Success**: successful attack
    - **Attack Attempt**: attack attempt
    - **Attack Blocked**: attack blocked
    - **Abnormal Behavior**: abnormal behavior
    - **Collapsible Host**: server compromised
    - **System Vulnerability**: system vulnerability
  data_list.[N].chk_probe
    string    **Definition**
    ID of the RASP probe that detects an attack event. It is used to locate the probe type and detection module.
    **Range**
    The value contains 1 to 128 characters, including letters, numbers, periods (.), hyphens (-), and underscores (_). It is a predefined probe ID.
  data_list.[N].chk_rule
    string    **Definition**
    Unique ID of a detection rule that triggers a protection event. It is used to associate the specific protection rule configuration.
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, and underscores (_). It is a predefined rule ID (for example, ExpressionInject).
  data_list.[N].chk_rule_desc
    string    **Definition**
    Detailed description of a detection rule that triggers a protection event, which describes the detection logic and purpose of the rule.
    **Range**
    The value can contain 0 to 512 characters, including letters, numbers, and common punctuation marks. If the value is empty, no rule description is available.
  data_list.[N].exist_bug
    string    **Definition**
    Whether the attack is caused by application vulnerabilities. (Its value can be **yes** or **no**.)
    **Range**
    - **yes**: There is such a vulnerability.
    - **no**: There are no such vulnerabilities.
    - **unknown**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "alarm_time": 1736414463000,
      "app_stack": "com.huawei.hisec.secshield.vulnsblock.**********shieldAndEscapeReturn(*******:225)",
      "attack_input_name": "request_body",
      "attack_input_value": "xxx",
      "attack_tag": "Attack Success",
      "chk_probe": "EI-TemplateAwareExpressionParser.parseExpression",
      "chk_rule": "ExpressionInject",
      "chk_rule_desc": "the length of the expression over max length, length: 2908",
      "event_name": "ExpressionInject",
      "exist_bug": "yes",
      "host_name": "test-lmh-003",
      "private_ip": "192.168.0.97",
      "query_string": "",
      "req_headers": "{\"accept\":[\"*/*\"],\"host\":[\"127.0.0.1:8080\"],\"user-agent\":[\"curl/7.81.0\"]}",
      "req_method": "GET",
      "req_params": "",
      "req_path": "",
      "req_protocol": "HTTP/1.1",
      "req_src_ip": "127.0.0.1",
      "req_url": "/fileless",
      "severity": "High"
    }
  ],
  "total_num": 21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
