# UpdateV2xEdgeApp

**升级边缘应用前需确保**：

- Edge处于在线状态。相关方法请参见：[查询Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0003.html)。

- 待升级的应用版本状态已更新至发布。相关方法请参见：[更新应用版本状态](https://support.huaweicloud.com/api-v2x/v2x_04_0105.html)

如升级边缘应用接口调用成功，稍后边缘设备将会自动升级至新版本无需手动操作。自动安装完成后应用将处于运行中的状态。

**关于应用在设备侧升级的耗时问题**：

&emsp;&emsp;从边缘应用升级成功到处于运行中状态的耗时取决于边缘设备所处的网络状况以及应用镜像包的大小，可通过查询边缘应用获取边缘应用部署状态。相关方法请参见：[查询边缘应用](https://support.huaweicloud.com/api-v2x/v2x_04_0115.html)

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/v2x-edges/{{v2x_edge_id}}/apps/{{edge_app_id}}`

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
    required    string    path    **参数说明**：应用唯一ID，升级边缘应用前应先部署边缘应用，方法参见：[部署边缘应用](https://support.huaweicloud.com/api-v2x/v2x_04_0112.html)。
    
    **取值范围**：只允许字母、数字、下划线（_）、连接符（-）、美元符号（$）的组合。
  --v2x_edge_id
    required    string    path    **参数说明**：Edge ID，用于唯一标识一个Edge，创建Edge后获得。方法参见 [创建Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0078.html)。
  --app_version
    required    string    body    **参数说明**：应用版本，比如1.0.0，升级边缘应用版本时应确保应用版本状态为发布（PUBLISHED），查询应用版本状态方法参见：[查询应用版本详情](https://support.huaweicloud.com/api-v2x/v2x_04_0104.html)，更新应用版本状态方法参见：[更新应用版本状态](https://support.huaweicloud.com/api-v2x/v2x_04_0105.html)。
    
    **取值范围**：只允许小写字母、数字、连接符（-）、点（.）的组合且要以小写字母或数字开头和结尾。
```

## 请求示例

1. 执行 `hcloud DRIS UpdateV2xEdgeApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS UpdateV2xEdgeApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_version": "value"
  },
  "path": {
    "edge_app_id": "value",
    "project_id": "value",
    "v2x_edge_id": "value"
  }
}
```

```bash
hcloud DRIS UpdateV2xEdgeApp --cli-profile=profileName --cli-jsonInput=request.json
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
