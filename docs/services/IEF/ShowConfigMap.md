# ShowConfigMap

查询一个配置项详情

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/configmaps/{{configmap_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --configmap_id
    required    string    path    配置项ID
```

## 请求示例

```bash
hcloud IEF ShowConfigMap --cli-profile=profileName --project_id=value --configmap_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configmap.id
    string    配置项ID
  configmap.name
    string    配置项名称
  configmap.description
    string    配置项描述
  configmap.configs.{*}
    string    配置项键列表
  configmap.project_id
    string    项目ID
  configmap.created_at
    string    创建时间
  configmap.updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configmap": {
    "configs": {
      "key1": "val1",
      "key3": "val3"
    },
    "created_at": "2018-07-16T13:41:25.347335",
    "description": "this is a test cm2",
    "id": "12ns9eb6cc0d49a0941df2f31283mds8 ",
    "name": "test-cm",
    "project_id": "d16e6eb6cc0d49a0941df2f31285757a",
    "updated_at": "2018-07-19T13:41:25.347335"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
