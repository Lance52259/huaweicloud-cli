# UpdateParams

修改数据库参数。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/{{job_id}}/params`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --job_id
    required    string    path    任务ID
  --group
    required    string    body    参数分组
  --params.[N].key
    required    string    body    数据库参数名
  --params.[N].target_value
    required    string    body    目标数据库参数值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS UpdateParams/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateParams/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group": "common",
    "params": [
      {
        "key": "string",
        "target_value": "string"
      }
    ]
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS UpdateParams/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  success
    boolean    修改参数是否成功
  should_restart
    string    是否需要重启
  error_code
    string    错误码
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "should_restart": "false",
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
