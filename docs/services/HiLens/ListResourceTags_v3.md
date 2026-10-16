# ListResourceTags

专业版HiLens控制台标签管理，查询某种资源类型的所有标签，返回标签列表。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tag-mgr/{{resource_type}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_type
    required    string    path    资源类型
```

## 请求示例

```bash
hcloud HiLens ListResourceTags/v3 --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tags.[N].resource_id
    string    资源ID，不同资源（节点，部署，配置项，密钥）有不同的资源ID
  tags.[N].key
    string    标签键，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  tags.[N].value
    string    标签值，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "k1",
      "resource_id": "hilens-5b54c065e57c47e0bb44291a07371dd8",
      "value": "v1"
    },
    {
      "key": "k3",
      "resource_id": "hilens-8c6d32ab93ba49e9b8d149dbfd410e7f",
      "value": "v2"
    },
    {
      "key": "k3",
      "resource_id": "hilens-19a27038ee2f437ab41241a64a907589",
      "value": "v3"
    },
    {
      "key": "k4",
      "resource_id": "hilens-0cbda3fa887a4e00ad1fe82453b671e1",
      "value": "v4"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
