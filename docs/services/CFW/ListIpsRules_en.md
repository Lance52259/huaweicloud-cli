# ListIpsRules

This API is used to obtain the IPS rule list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ips-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **0** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --affected_application_like
    optional    integer    query    Keywords for querying affected objects, including **Others**, **Sun**, **Apache**, **IBM**, **VMware**, **WordPress**, **Adobe**, **Oracle**, and **Google Chrome**.
  --create_time
    optional    integer    query    Year when an IPS rule was created.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --ips_cve_like
    optional    integer    query    Keyword for querying the CVE ID. A CVE ID is the vulnerability ID stored in the CVE vulnerability database.
  --ips_group
    optional    integer    query    IPS group, which is distinguished by the IPS interception mode. It can be **0** (observation), **1** (strict), **2** (medium), or **3** (loose).
  --ips_id
    optional    string    query    IPS rule ID.
  --ips_level
    optional    integer    query    IPS severity. It can be **CRITICAL**, **HIGH**, **MEDIUM**, or **LOW**.
  --ips_name_like
    optional    string    query    Keyword for querying an IPS rule name.
  --ips_rules_type_like
    optional    integer    query    IPS rule type. The types include vulnerability scan, hacker tool detection, and Trojan detection.
  --ips_status
    optional    string    query    IPS rule status. It can be **OBSERVE** (observation), **ENABLE** (interception), **CLOSE** (disabled), **DEFAULT** (restored to default), or **ALL_DEFAULT** (globally restored to default).
  --is_updated_ips_rule_queried
    optional    boolean    query    Whether to query the updated IPS rule library. **true**: Query updated rules (rules in the virtual patch rule library). **false**: Query the rules in the basic defense rule library.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListIpsRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListIpsRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "affected_application_like": 1,
    "create_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ips_cve_like": 1,
    "ips_group": 1,
    "ips_id": "value",
    "ips_level": 1,
    "ips_name_like": "value",
    "ips_rules_type_like": 1,
    "ips_status": "value",
    "is_updated_ips_rule_queried": true,
    "limit": 1,
    "object_id": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListIpsRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.fw_instance_id
    string    Firewall ID.
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.object_id
    string    Protected object ID.
  data.offset
    integer    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  data.records.[N].affected_application
    string    Affected objects, including **Others**, **Sun**, **Apache**, **IBM**, **VMware**, **WordPress**, **Adobe**, **Oracle**, and **Google Chrome**.
  data.records.[N].create_time
    string    Year when an IPS rule was created.
  data.records.[N].default_status
    string    Default status.
  data.records.[N].ips_cve
    string    cve id
  data.records.[N].ips_group
    string    IPS group, which is distinguished by the IPS interception mode. It can be **0** (observation), **1** (strict), **2** (medium), and **3** (loose).
  data.records.[N].ips_id
    string    IPS rule ID.
  data.records.[N].ips_level
    string    IPS severity. It can be **CRITICAL**, **HIGH**, **MEDIUM**, or **LOW**.
  data.records.[N].ips_name
    string    IPS rule name.
  data.records.[N].ips_rules_type
    string    IPS rule type, including vulnerability scan, hacker tool detection, and Trojan detection.
  data.records.[N].ips_status
    string    IPS rule status. It can be **OBSERVE** (observation), **ENABLE** (interception), **CLOSE** (disabled), **DEFAULT** (restored to default), or **ALL_DEFAULT** (globally restored to default).
  data.total
    integer    Query the total number of IPS rules.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "fw_instance_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
    "limit": 1000,
    "offset": 1,
    "records": [
      {
        "affected_application": "Others",
        "create_time": "2015",
        "default_status": "CLOSE",
        "ips_group": "STRICTLY",
        "ips_id": "340710",
        "ips_level": "MEDIUM",
        "ips_name": "WEBC2-QBP login response 1 - related to embedded CnC APT1",
        "ips_rules_type": "Trojan.",
        "ips_status": "CLOSE"
      },
      {
        "affected_application": "Others",
        "create_time": "2015",
        "default_status": "CLOSE",
        "ips_group": "STRICTLY",
        "ips_id": "340922",
        "ips_level": "MEDIUM",
        "ips_name": "Win32/Fujacks activities.",
        "ips_rules_type": "Trojan.",
        "ips_status": "CLOSE"
      }
    ],
    "total": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
