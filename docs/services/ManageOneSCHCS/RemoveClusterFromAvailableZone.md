# RemoveClusterFromAvailableZone

移除可用分区下的集群信息。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/orchestration/v3.0/fcserviceaccess/clusters/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --id
    required    string    path    集群ID。
  --available_zone_id
    required    string    query    可用分区ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS RemoveClusterFromAvailableZone --cli-profile=profileName --id=value --available_zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
