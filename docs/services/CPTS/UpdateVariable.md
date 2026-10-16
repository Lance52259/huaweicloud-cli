# UpdateVariable

修改变量

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/variables/{{test_suite_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --[N].id
    optional    integer    body    变量id
  --[N].name
    optional    string    body    变量名称
  --[N].variable.[N]
    optional    array<object>    body    变量值
  --[N].variable_type
    optional    integer    body    变量类型（1：整数；2：枚举；3：文件[；5：文本](tag:hws,hws_hk)
```

## 请求示例

1. 执行 `hcloud CPTS UpdateVariable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPTS UpdateVariable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": 1,
    "name": "value",
    "variable": [
      {}
    ],
    "variable_type": 1
  },
  "path": {
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS UpdateVariable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  code
    string    响应码
  json.variable_id
    integer    变量id
  message
    string    响应消息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "variable_id": 44244
  },
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
