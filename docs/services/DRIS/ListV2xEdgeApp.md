# ListV2xEdgeApp

查询边缘应用列表

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/v2x-edges/{{v2x_edge_id}}/apps`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和连接符（-）的组合，长度36。
  --v2x_edge_id
    required    string    path    **参数说明**：Edge ID，用于唯一标识一个Edge，创建Edge后获得。方法参见 [创建Edge](https://support.huaweicloud.com/api-v2x/v2x_04_0078.html)。
  --limit
    optional    integer    query    **参数说明**：每页记录数。
  --offset
    optional    integer    query    **参数说明**：分页查询时的页码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRIS ListV2xEdgeApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS ListV2xEdgeApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "v2x_edge_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRIS ListV2xEdgeApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数说明**：满足查询条件的记录数。
  apps.[N].v2x_edge_id
    string    **参数说明**：Edge ID，用于唯一标识一个Edge。
  apps.[N].edge_app_id
    string    **参数说明**：用户自定义应用唯一ID。
  apps.[N].app_version
    string    **参数说明**：应用版本，比如1.0.0。
  apps.[N].status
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
  "apps": [
    {
      "app_version": "1.0.0",
      "edge_app_id": "test-app",
      "status": "RUNNING",
      "v2x_edge_id": "74297d76-6f99-4fe2-a435-1e27a524e4c8"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
