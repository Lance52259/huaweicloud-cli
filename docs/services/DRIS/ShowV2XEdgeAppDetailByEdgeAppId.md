# ShowV2XEdgeAppDetailByEdgeAppId

查询边缘应用

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/v2x-edges/{{v2x_edge_id}}/apps/{{edge_app_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --edge_app_id
    required    string    path    **参数说明**：用户自定义应用唯一ID。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）、美元符号（$）的组合。
  --v2x_edge_id
    required    string    path    **参数说明**：Edge ID，用于唯一标识一个Edge，创建Edge后获得。方法参见 [创建Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0078.html)。
```

## 请求示例

```bash
hcloud DRIS ShowV2XEdgeAppDetailByEdgeAppId --cli-profile=profileName --project_id=value --edge_app_id=value --v2x_edge_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  v2x_edge_id
    string    **参数说明**：Edge ID，用于唯一标识一个Edge。
  edge_app_id
    string    **参数说明**：用户自定义应用唯一ID。
  app_version
    string    **参数说明**：应用版本，比如1.0.0。
  status
    string    **参数说明**：应用部署状态。
    
    **取值范围**：
    
    - UNINSTALLED：待部署
    
    - INSTALLED：部署中
    
    - OFFLINE：离线
    
    - ONLINE：在线
    
    - UPGRADING：升级中
    
    - DELETING：删除中
    
    - RUNNING：运行中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_version": "1.0.1",
  "edge_app_id": "test-app",
  "status": "RUNNING",
  "v2x_edge_id": "74297d76-6f99-4fe2-a435-1e27a524e4c8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
