# CreateTemplate

创建模板

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/templates`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID
  --template_contents.[N]
    required    array<string>    body    模板项
  --template_name
    required    string    body    模板名称
```

## 请求示例

1. 执行 `hcloud BCC CreateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC CreateTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "template_contents": [
      {}
    ],
    "template_name": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud BCC CreateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_id
    string    模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_id": "68483ad35fff30c54c1aaaaa"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
