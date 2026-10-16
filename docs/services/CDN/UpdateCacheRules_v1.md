# UpdateCacheRules

设置CDN节点上缓存资源的缓存策略。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/cache`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --cache_config.compress.compress_switch
    optional    integer    body    GZIP压缩开关。0关闭。1打开。
  --cache_config.follow_origin
    optional    boolean    body    缓存规则是否遵循源站。
  --cache_config.ignore_url_parameter
    optional    boolean    body    是否忽略url中的参数。
  --cache_config.rules.[N].content
    optional    string    body    缓存匹配设置。  当rule_type为0时，为空。 
    当rule_type为1时，为文件后缀，输入首字符为“.”，以“;”进行分隔，如.jpg;.zip;.exe，并且输入的文件名后缀总数不超过20个。
    当rule_type为2时，为目录，输入要求以“/”作为首字符，以“;”进行分隔，如/test/folder01;/test/folder02，并且输入的目录路径总数不超过20个。
    当rule_type为3时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，如/test/index.html或/test/\*.jpg。
  --cache_config.rules.[N].priority
    optional    integer    body    此条配置的优先级, 默认值1，数值越大，优先级越高。取值范围为1-100，优先级不能相同。
  --cache_config.rules.[N].rule_type
    optional    integer    body    0：全部类型，表示匹配所有文件，默认值。  1：文件类型，表示按文件后缀匹配。  2：文件夹类型，表示按目录匹配。  3：文件全路径类型，表示按文件全路径匹配。 5：缓存首页。
  --cache_config.rules.[N].ttl
    optional    integer    body    缓存时间。最大支持365天。
  --cache_config.rules.[N].ttl_type
    optional    integer    body    缓存时间单位。1：秒；2：分；3：小时；4：天。
```

## 请求示例

1. 执行 `hcloud CDN UpdateCacheRules/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateCacheRules/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cache_config": {
      "compress": {
        "compress_switch": 1
      },
      "follow_origin": true,
      "ignore_url_parameter": true,
      "rules": [
        {
          "content": "value",
          "priority": 1,
          "rule_type": 1,
          "ttl": 1,
          "ttl_type": 1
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

```bash
hcloud CDN UpdateCacheRules/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cache_config.ignore_url_parameter
    boolean    是否忽略url中的参数。
  cache_config.follow_origin
    boolean    缓存规则是否遵循源站。
  cache_config.compress.compress_switch
    integer    GZIP压缩开关。0关闭。1打开
  cache_config.compress.compress_rules.[N].compress_type
    string    GZIP压缩类型（目前只支持 gzip）
  cache_config.compress.compress_rules.[N].compress_file_type
    string    GZIP压缩文件类型（文件后缀竖线分割，如：.js|.html|.css|.xml）
  cache_config.rules.[N].rule_type
    integer    0：全部类型，表示匹配所有文件，默认值。  1：文件类型，表示按文件后缀匹配。  2：文件夹类型，表示按目录匹配。  3：文件全路径类型，表示按文件全路径匹配。 5：缓存首页。
  cache_config.rules.[N].content
    string    缓存匹配设置。  当rule_type为0时，为空。 
    当rule_type为1时，为文件后缀，输入首字符为“.”，以“;”进行分隔，如.jpg;.zip;.exe，并且输入的文件名后缀总数不超过20个。
    当rule_type为2时，为目录，输入要求以“/”作为首字符，以“;”进行分隔，如/test/folder01;/test/folder02，并且输入的目录路径总数不超过20个。
    当rule_type为3时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，如/test/index.html或/test/\*.jpg。
  cache_config.rules.[N].ttl
    integer    缓存时间。最大支持365天。
  cache_config.rules.[N].ttl_type
    integer    缓存时间单位。1：秒；2：分；3：小时；4：天。
  cache_config.rules.[N].priority
    integer    此条配置的优先级, 默认值1，数值越大，优先级越高。取值范围为1-100，优先级不能相同。
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
