# DeleteQOSTemplate

删除QoS规格。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/orchestration/v3.0/fcvpc/qostemplates/{{qos_template_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --qos_template_id
    required    string    path    QoS规格ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteQOSTemplate --cli-profile=profileName --qos_template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
