# CreateModelArtsAgency

创建ModelArts委托接口用于创建包含OBS、SWR、IEF等依赖服务的ModelArts委托。该接口适用于以下场景：当需要配置ModelArts访问OBS、SWR、IEF等服务的权限时，用户可通过此接口创建委托。使用该接口的前提条件是用户具备创建委托的权限，并且需要在IAM系统中具备相应的权限。创建完成后，ModelArts将被授权访问OBS、SWR、IEF等服务，从而能够正常执行数据存储、镜像拉取、模型部署等功能。若用户无权限创建委托或依赖服务未配置，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agency_name_suffix
    optional    string    body    委托名称后缀。
    
    长度不大于50位。
    
    委托名称前缀固定为ma_agency。
    
    如该字段为iam-user01，则创建出来的委托名称为ma_agency_iam-user01。
    
    默认为空，表示创建名称为modelarts_agency的委托。
  --agency_services.[N].actions.[N]
    optional    array<string>    body    **参数解释**：该服务下的细粒度权限操作列表，格式为 服务:资源:操作，如 "evs:volumes:delete"
    **约束限制**：不涉及。
    **取值范围**：长度限制为256个字符。
    **默认取值**：空。
  --agency_services.[N].service_id
    optional    string    body    **参数解释**：服务ID。服务ID，标识目标云服务（如 "19" 代表 EVS）
    **约束限制**：不涉及。
    **取值范围**：长度限制为64个字符。
    **默认取值**：空。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateModelArtsAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateModelArtsAgency --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name_suffix": "iam-user01",
    "agency_services": [
      {
        "actions": [
          {}
        ],
        "service_id": 19
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateModelArtsAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "ma_agency_iam-user01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
