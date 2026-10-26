# ListSecurityDatasourceUrls

查询url信息

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/security/permission-sets/datasource/urls`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_id
    optional    string    query    集群id
  --datasource_type
    optional    string    query    数据源类型,HIVE
  --parent_permission_set_id
    optional    string    query    父权限集ID。获取方法请参见[查询权限集列表](ListSecurityPermissionSets.xml)
    注意：
    * 当该值为父权限集ID时，则基于父权限集中的权限查询
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "datasource_type": "value",
    "parent_permission_set_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ListSecurityDatasourceUrls --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总条数
  urls.[N].name
    string    url路径名称
  urls.[N].contains
    boolean    父权限集是否包含此权限, true包含, false不包含, null未检测
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "urls": [
    {
      "contains": true,
      "name": "obs:/root/tmp/test"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
