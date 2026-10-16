# DeleteConfigMap

根据配置项id删除某个配置项

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/ai-mgr/configmaps/{{config_map_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --config_map_id
    required    string    path    配置项ID，从专业版HiLens控制台配置项管理[获取配置项列表](listConfigMapUsingGET.xml)获取
```

## 请求示例

```bash
hcloud HiLens DeleteConfigMap/v3 --cli-profile=profileName --project_id=value --config_map_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configmap.id
    string    配置项id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configmap": {
    "id": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
