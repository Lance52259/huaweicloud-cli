# ListApiVersion

返回当前API所有可用的版本（仅针对OpenStack原生接口）。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud VPC ListApiVersion/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  versions.[N].status
    string    API版本的状态：
     - CURRENT（当前版本）
     - STABLE（稳定版本）
     - DEPRECATED（废弃版本）
  versions.[N].id
    string    API版本
  versions.[N].links.[N].href
    string    API链接
  versions.[N].links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "id": "v2.0",
      "links": [
        {
          "href": "https://vpc.cn-north-1.myhuaweicloud.com/v2.0",
          "rel": "self"
        }
      ],
      "status": "CURRENT"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
