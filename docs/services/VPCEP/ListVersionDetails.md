# ListVersionDetails

查询VPC终端节点接口版本列表。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud VPCEP ListVersionDetails --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].status
    string    版本状态。   - CURRENT：表示该版本为主推版本。   - SUPPORT：表示为老版本，但是现在还在继续支持。   -DEPRECATED：表示为废弃版本，存在后续删除的可能。
  versions.[N].id
    string    版本ID。
    - v1：当前主推版本
  versions.[N].updated
    string    版本发布时间。采用UTC时间格式，格式为：YYYY-MMDDTHH:MM:SSZ
  versions.[N].version
    string    支持的版本号。
  versions.[N].min_version
    string    支持的微版本号。若该版本API不支持微版本，则为空。
  versions.[N].links.[N].href
    string    当前API版本的引用地址。
  versions.[N].links.[N].type
    string    发送的实体的MIME类型，取值为application/json。
  versions.[N].links.[N].rel
    string    当前API版本和被引用地址的关系。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v1",
      "links": [
        {
          "href": "https://{vpcep_uri}/v1",
          "rel": "self",
          "type": "application/json"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-30T00:00:00Z",
      "version": "1"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
