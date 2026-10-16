# DeleteServiceSet

删除服务组

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/service-sets/{{set_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --set_id
    required    string    path    服务组id，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --fw_instance_id
    optional    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
```

## 请求示例

```bash
hcloud CFW DeleteServiceSet --cli-profile=profileName --project_id=value --set_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    服务组Id
  data.name
    string    服务组名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "221cfdca-3abf-4c30-ab0d-516a03c70866",
    "name": "test"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200004",
  "error_msg": "所删除资源被引用，删除失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
