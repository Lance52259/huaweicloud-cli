# BatchRebootInstance

批量重启边缘实例。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST 01 /v1/cloudservers/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --reboot.servers.[N].id
    optional    string    body    对象ID，uuid。
  --reboot.type
    optional    string    body    重启类型： 
    
    - SOFT：普通重启。 
    - HARD：强制重启。
    
    > 重启必须指定重启类型。
```

## 请求示例

```bash
hcloud IEC BatchRebootInstance --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "3c35a99c76a887cc0176ae2fd3b33666"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
