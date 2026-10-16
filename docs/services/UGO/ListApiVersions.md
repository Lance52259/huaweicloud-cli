# ListApiVersions

查询API版本信息列表。

- 云服务：UGO（UGO）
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
hcloud UGO ListApiVersions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].id
    string    版本ID。
  versions.[N].links
    string    版本详情的URL地址。
  versions.[N].version
    string    该版本API的微版本信息。
  versions.[N].status
    string    版本的状态。
  versions.[N].updated
    string    版本更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v1",
      "links": "",
      "status": "CURRENT",
      "updated": "2021-05-24T05:44:04Z",
      "version": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
