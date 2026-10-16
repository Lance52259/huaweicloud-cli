# CreateRule

创建权限策略

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`POST /v1/permissions/rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --metadata.name
    required    string    body    权限策略名称
  --spec.contents.[N].resources.[N]
    optional    array<string>    body    资源列表
  --spec.contents.[N].verbs.[N]
    optional    array<string>    body    动作列表
  --spec.description
    optional    string    body    权限策略描述信息
  --spec.iamUserIDs.[N]
    optional    array<string>    body    权限策略关联的IAM用户信息
  --spec.type
    optional    string    body    权限策略类型，只允许四种类型：readonly/develop/admin/custom
```

## 请求示例

1. 执行 `hcloud UCS CreateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS CreateRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "metadata": {
      "name": "value"
    },
    "spec": {
      "contents": [
        {
          "resources": [
            {}
          ],
          "verbs": [
            {}
          ]
        }
      ],
      "description": "value",
      "iamUserIDs": [
        {}
      ],
      "type": "value"
    }
  }
}
```

```bash
hcloud UCS CreateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  uid
    string    权限策略的UID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "uid": "xxxx-xxxx-xxxx-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
