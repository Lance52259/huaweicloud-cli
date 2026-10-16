# ListTagsByResourceType

查询指定项目中实例类型的所有资源标签集合

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{resource_type}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --resource_type
    required    string    path    资源类型
    - ief-edge_node
    - ief-deployment
    - ief-application
    - ief-device
```

## 请求示例

```bash
hcloud IEF ListTagsByResourceType --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].key
    string    标签key值，长度取值范围为1~36， 仅允许大小写英文字母、数字、下划线、中划线
  tags.[N].values.[N]
    array<string>    标签value值，长度取值范围为0~43， 仅允许大小写英文字母、数字、下划线、中划线
  count
    integer    标签数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 5,
  "tags": [
    {
      "key": "deployer",
      "values": [
        "hwg"
      ]
    },
    {
      "key": "batchjob",
      "values": [
        "batchjob"
      ]
    },
    {
      "key": "2",
      "values": [
        "2"
      ]
    },
    {
      "key": "aaa",
      "values": [
        "bbb"
      ]
    },
    {
      "key": "autotest",
      "values": [
        "autotest"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
