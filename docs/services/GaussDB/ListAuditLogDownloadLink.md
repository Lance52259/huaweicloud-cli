# ListAuditLogDownloadLink

获取全量SQL的临时下载链接。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instance/{{instance_id}}/auditlog/download-link`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --end_time
    required    string    query    结束时间，不得晚于当前时间。格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --start_time
    required    string    query    开始时间，不得早于实例创建时间。格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --last_file_name
    optional    string    query    上次查询的最后一个文件的文件名。
    - 若输入，则从该文件名以后按字典顺序开始查询。
    - 若不输入，则从第一个文件开始查询。
  --limit
    optional    integer    query    一次查询返回的文件数量。
    
    默认值为10，取值范围：1~50之间的整数值。
  --node_id
    optional    string    query    节点ID。
    - 若输入，则只获取该节点的全量SQL下载链接。
    - 若不输入，则获取该实例所有节点的全量SQL下载链接。
```

## 请求示例

1. 执行 `hcloud GaussDB ListAuditLogDownloadLink --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListAuditLogDownloadLink --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "last_file_name": "value",
    "limit": 1,
    "node_id": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud GaussDB ListAuditLogDownloadLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  files.[N].name
    string    文件名。
  files.[N].size
    integer    文件大小，单位：KB。
  files.[N].updated_time
    string    SQL文件最后一次修改时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始，Z指时区偏移量，例如偏移1个小时显示为+0100。
  files.[N].download_link
    string    文件下载链接。
  files.[N].link_expired_time
    string    下载链接过期时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始，Z指时区偏移量，例如偏移1个小时显示为+0100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "files": [
    {
      "download_link": "https://obs.obs.domainname.com/bucketname/userid_instanceid/20230706/SQLAudit/xxxxxx",
      "link_expired_time": "2023-07-13T012:30:36+0800",
      "name": "20230706023359_669a94abef9f4979b2dfba92f48f4042in07_b051c8f7b98f4deeaf88ba97c8daba9dno07_SQLAudit_903bdbb6-1ba5-11ee-8b97-fa163ef0f8c2",
      "size": 928,
      "updated_time": "2023-07-06T02:43:57+0800"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
