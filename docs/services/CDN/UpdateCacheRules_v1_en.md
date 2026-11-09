# UpdateCacheRules

This API is used to configure a content cache rule for CDN nodes.

- Service: CDN (CDN)
- API Version: v1
- Request: `PUT /v1.0/cdn/domains/{{domain_id}}/cache`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Domain name ID.
  --enterprise_project_id
    optional    string    query    Enterprise project that the domain name to be modified belongs to. This parameter is valid only when the enterprise project function is enabled. The value **all** indicates all projects. This parameter is mandatory when you use an IAM user to call this API.
    
    Obtain the enterprise project ID by calling the ListEnterpriseProject API of Enterprise Project Management Service (EPS).
  --cache_config.compress.compress_switch
    optional    integer    body    Specifies whether gzip compression is enabled. Possible values: **0** (disabled) and **1** (enabled).
  --cache_config.follow_origin
    optional    boolean    body    Specifies whether to enable origin cache control.
  --cache_config.ignore_url_parameter
    optional    boolean    body    Specifies whether to ignore URL parameters.
  --cache_config.rules.[N].content
    optional    string    body    Specifies the content that matches **rule_type**.
     If **rule_type** is set to **0**, this parameter is empty.
     If **rule_type** is set to **1**, the value of this parameter is a list of file name extensions. A file name extension starts with a period (.). File name extensions are separated by semicolons (;), for example, **.jpg;.zip;.exe**.
     If **rule_type** is set to **2**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by semicolons (;), for example, **/test/folder01;/test/folder02**.
     If **rule_type** is set to **3**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported. For example, **/test/index.html** and **/test/\*.jpg**.
  --cache_config.rules.[N].priority
    optional    integer    body    Specifies the priority weight of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The weight values must be unique.
  --cache_config.rules.[N].rule_type
    optional    integer    body    **0**: All types of files are matched. It is the default value. **1**: Files are matched based on their suffixes. **2**: Files are matched based on their directories. **3**: Files are matched based on their full paths.
  --cache_config.rules.[N].ttl
    optional    integer    body    Specifies the cache age. The maximum cache age is 365 days.
  --cache_config.rules.[N].ttl_type
    optional    integer    body    Specifies the unit of the cache age. Possible values: **1** (second), **2** (minute), **3** (hour), and **4** (day).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN UpdateCacheRules/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN UpdateCacheRules/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cache_config": {
      "compress": {
        "compress_switch": 0
      },
      "follow_origin": true,
      "ignore_url_parameter": true,
      "rules": [
        {
          "content": "string",
          "priority": 0,
          "rule_type": 0,
          "ttl": 0,
          "ttl_type": 0
        }
      ]
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN UpdateCacheRules/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cache_config.ignore_url_parameter
    boolean    Specifies whether to ignore URL parameters.
  cache_config.follow_origin
    boolean    Specifies whether to enable origin cache control.
  cache_config.compress.compress_switch
    integer    Specifies whether gzip compression is enabled. Possible values: **0** (disabled) and **1** (enabled).
  cache_config.compress.compress_rules.[N].compress_type
    string    Specifies the compression type. Currently, the value can only be set to **gzip**.
  cache_config.compress.compress_rules.[N].compress_file_type
    string    Specifies the file types supported by gzip compression. File types are separated by vertical bars (|), for example, **.js|.html|.css|.xml**.
  cache_config.rules.[N].rule_type
    integer    **0**: All types of files are matched. It is the default value. **1**: Files are matched based on their suffixes. **2**: Files are matched based on their directories. **3**: Files are matched based on their full paths.
  cache_config.rules.[N].content
    string    Specifies the content that matches **rule_type**.
     If **rule_type** is set to **0**, this parameter is empty.
     If **rule_type** is set to **1**, the value of this parameter is a list of file name extensions. A file name extension starts with a period (.). File name extensions are separated by semicolons (;), for example, **.jpg;.zip;.exe**.
     If **rule_type** is set to **2**, the value of this parameter is a list of directories. A directory starts with a slash (/). Directories are separated by semicolons (;), for example, **/test/folder01;/test/folder02**.
     If **rule_type** is set to **3**, the value of this parameter is a full path. A full path starts with a slash (/). Wildcard characters (\*) are supported. For example, **/test/index.html** and **/test/\*.jpg**.
  cache_config.rules.[N].ttl
    integer    Specifies the cache age. The maximum cache age is 365 days.
  cache_config.rules.[N].ttl_type
    integer    Specifies the unit of the cache age. Possible values: **1** (second), **2** (minute), **3** (hour), and **4** (day).
  cache_config.rules.[N].priority
    integer    Specifies the priority weight of this rule. The default value is **1**. A larger value indicates a higher priority. The value ranges from 1 to 100. The weight values must be unique.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cache_config": {
    "compress": {
      "compress_rules": [
        {
          "compress_file_type": ".js|.html|.css|.xml|.json|.shtml|.htm",
          "compress_type": "gzip"
        }
      ],
      "compress_switch": 1
    },
    "follow_origin": false,
    "ignore_url_parameter": false,
    "rules": [
      {
        "content": ".jpg;.png",
        "priority": 1,
        "rule_type": 1,
        "ttl": 30,
        "ttl_type": 3
      },
      {
        "content": "",
        "priority": 1,
        "rule_type": 0,
        "ttl": 600,
        "ttl_type": 1
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
