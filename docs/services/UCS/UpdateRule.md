# UpdateRule

更新权限策略

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/permissions/rules/{{ruleid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ruleid
    required    string    path    权限策略id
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

1. 执行 `hcloud UCS UpdateRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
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
  },
  "path": {
    "ruleid": "value"
  }
}
```

```bash
hcloud UCS UpdateRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
