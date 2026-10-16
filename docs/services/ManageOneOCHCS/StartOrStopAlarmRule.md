# StartOrStopAlarmRule

启动或停止一条告警规则。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}/action"
```


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}/action`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --alarm_id
    required    string    path    告警规则Id。
  --alarm_enabled
    required    boolean    body    告警是否启用。true：启动；false：停止。
```

## 请求示例

```bash
hcloud ManageOneOCHCS StartOrStopAlarmRule --cli-profile=profileName --project_id=value --alarm_id=value --alarm_enabled=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
