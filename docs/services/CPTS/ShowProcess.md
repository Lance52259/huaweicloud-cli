# ShowProcess

查询导入进度

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/test-suites/upload/processes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CPTS ShowProcess --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  json.details.[N].id
    integer    导入进度Id
  json.details.[N].name
    string    工程名称
  json.details.[N].status
    integer    导入状态（0：导入中；1：成功；2：失败）
  json.details.[N].cause
    string    失败原因
  json.process_status
    integer    总状态（0：导入中；1：导入完成）
  extend
    string    扩展信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "json": {
    "details": [
      {
        "cause": "",
        "id": 0,
        "name": "工程名称",
        "status": 1
      }
    ],
    "process_status": 1
  },
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
