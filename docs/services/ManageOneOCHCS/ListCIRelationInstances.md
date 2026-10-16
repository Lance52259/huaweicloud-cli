# ListCIRelationInstances

查询指定CI关系的实例数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/relations/{{relation-name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --relation-name
    required    string    path    关系名称，和《资源北向模型》中的关系类型保持一致。
  --pageNo
    optional    integer    query    页码，1对应第一页。
  --pageSize
    optional    integer    query    页大小，与pageNo配合使用。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListCIRelationInstances --cli-profile=profileName --relation-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "id": 1,
      "ipAddress": "127.0.0.1",
      "key": "123",
      "last_Modified": 1,
      "portId": 5361208579524737000,
      "projectId": "123",
      "relation_Id": 1,
      "relation_Name": "1",
      "subnetId": 8331110280058421000
    }
  ],
  "pageSize": 20,
  "totalNum": 1,
  "totalPageNo": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
