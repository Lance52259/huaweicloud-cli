# ListDevServerImages

查询Lite Server镜像列表接口用于获取系统中所有可用的Lite Server镜像信息。该接口适用于以下场景：当用户需要了解可用的Lite Server镜像，以便在创建或调整Lite Server实例时选择合适的镜像时，可以通过此接口获取镜像列表。使用该接口的前提条件是用户已登录并具有查询镜像列表的权限。查询操作完成后，接口将返回所有可用的Lite Server镜像信息，包括镜像ID、名称、架构类型等。若用户无权限操作或系统中没有可用的镜像，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dev-servers/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_name
    optional    string    query    **参数解释**：规格名称。
    **约束限制**：^.{1,128}$。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --server_type
    optional    string    query    **参数解释**：server_type。
    **约束限制**：不涉及。
    **取值范围**：
     - BMS
     - ECS
     - HPS
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ListDevServerImages --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  current
    integer    **参数解释**：当前页数。
    **取值范围**：不涉及。
  data.[N].arch
    string    **参数解释**：服务器镜像架构类型。
    **取值范围**：
    - ARM
    - X86
  data.[N].image_id
    string    **参数解释**：服务器镜像ID。
    **取值范围**：^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$。
  data.[N].name
    string    **参数解释**：服务器镜像名称。表示服务器镜像的名称。
    **约束限制**：不涉及。
    **取值范围**：1 - 256字符
    **默认取值**：不涉及。
  data.[N].server_type
    string    **参数解释**：服务器类型。
    **取值范围**：
    - BMS：裸金属服务器
    - ECS：弹性云服务器
    - HPS：超节点服务器
  data.[N].status
    string    **参数解释**：服务器镜像状态。
    **取值范围**：
    - ACTIVE
    - INACTIVE
  pages
    integer    **参数解释**：总的页数。
    **取值范围**：不涉及。
  size
    integer    **参数解释**：每一页的数量。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：总的记录数量。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "current": 1,
  "data": [
    {
      "arch": "ARM",
      "image_id": "d7811cdb-b0c6-44fe-9931-1f3b2b6ef477",
      "name": "ModelArts_Lite Server-Euler2.8_aarch64_CPU-20220913175531",
      "server_type": "ECS",
      "status": "ACTIVE"
    },
    {
      "arch": "X86",
      "image_id": "83f4aa72-53ec-4806-85b5-3f84082ba964",
      "name": "ModelArts_Lite Server-custom_x86_64_NPU-20230207093857",
      "server_type": "ECS",
      "status": "ACTIVE"
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
