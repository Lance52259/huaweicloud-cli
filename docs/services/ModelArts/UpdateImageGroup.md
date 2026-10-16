# UpdateImageGroup

更新镜像组接口用于更新镜像组的标签及说明信息。该接口适用于以下场景：当镜像说明需要修改，或者镜像的标签需要修改时，用户可通过此接口修改。使用该接口的前提条件是镜像组已存在且用户具有更新权限。更新操作完成后，镜像组对应的配置文件会。若镜像组不存在、用户无权限操作或镜像正在被使用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/images/group/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    **参数解释**：镜像组ID，ID格式为通用唯一识别码（Universally Unique Identifier，简称UUID）。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --read_me
    optional    string    body    **参数解释**：镜像组更新的概览信息。
    **约束限制**：不涉及。
    **取值范围**：长度限制30000个字符。
    **默认取值**：不涉及。
  --tags.[N].key
    optional    string    body    **参数解释**：标签键
    **约束限制**：最大支持20个标签键。
    **取值范围**：key值最大支持长度128
    **默认取值**：null。
  --tags.[N].value
    optional    string    body    **参数解释**：标签值
    **约束限制**：最大支持20个标签值。
    **取值范围**：value值最大支持长度255
    **默认取值**：null。
```

## 请求示例

1. 执行 `hcloud ModelArts UpdateImageGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts UpdateImageGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "read_me": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ModelArts UpdateImageGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    **参数解释**：镜像名称。
    **取值范围**：不涉及。
  create_at
    integer    **参数解释**：镜像创建的时间，单位：UTC毫秒。
    **取值范围**：不涉及。
  namespace
    string    **参数解释**：镜像所属的SWR组织。
    **取值范围**：不涉及。
  update_at
    integer    **参数解释**：镜像最后更新的时间，单位：UTC毫秒。
    **取值范围**：不涉及。
  version_count
    integer    **参数解释**：镜像版本个数。
    **取值范围**：不涉及。
  description
    string    **参数解释**：镜像描述信息。
    **取值范围**：不涉及。
  read_me
    string    **参数解释**：镜像指导。
    **取值范围**：不涉及。
  icon_name
    string    **参数解释**：镜像图标名称。
    **取值范围**：不涉及。
  id
    string    **参数解释**：镜像id。
    **取值范围**：不涉及。
  swr_instance_name
    string    **参数解释**：SWR企业版镜像仓库名称。
    **取值范围**：不涉及。
  swr_instance_id
    string    **参数解释**：SWR企业版镜像仓库ID。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_at": 1773668206040,
  "description": "custome_image",
  "icon_name": "Docker",
  "id": "0679184a-c22a-4326-b94d-011224ada4a4",
  "name": "pytorch",
  "namespace": "image_dev",
  "read_me": "read_me_test",
  "update_at": 1773668206040,
  "version_count": 1
}
```
### 成功响应示例（HTTP 204）

```json
{}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
