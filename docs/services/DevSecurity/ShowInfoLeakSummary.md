# ShowInfoLeakSummary

根据任务ID获取密钥和信息泄露统计数据

- 云服务：DevSecurity（DevSecurity）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sbc/task/summary/infoleak`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    任务ID，创建任务时返回的ID
```

## 请求示例

```bash
hcloud DevSecurity ShowInfoLeakSummary --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    object    响应信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "end_time": "2023-07-13 10:25:15",
    "file_count": 5,
    "items": [
      {
        "name": "Git地址",
        "result": 0
      },
      {
        "name": "IP",
        "result": 0
      },
      {
        "name": "硬编码密码",
        "result": 0
      },
      {
        "name": "弱口令",
        "result": 0
      },
      {
        "name": "硬编码密钥",
        "result": 0
      },
      {
        "name": "SVN地址",
        "result": 0
      }
    ],
    "start_time": "2023-07-13 10:25:04"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
