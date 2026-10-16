# DeleteScenes2

删除场景(scenes)应用分析能力插件。
> 当前接口不对外开放，用作已孵化的场景分析能力删除，使用人员是内部运维或专业服务人员。

- 云服务：GES（GES）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/graphs/scenes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scene_name
    required    string    query    待删除的场景名称。
  --application_name
    optional    string    query    应用程序名字。
```

## 请求示例

```bash
hcloud GES DeleteScenes2/v2 --cli-profile=profileName --project_id=value --scene_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    删除场景(scenes)结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GES.7016",
  "error_msg": "请求体或者请求头不合法。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
