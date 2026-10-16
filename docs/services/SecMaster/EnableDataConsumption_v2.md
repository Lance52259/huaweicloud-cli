# EnableDataConsumption

开启实时消费

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/consumption`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster EnableDataConsumption/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_name
    string    表名称
  dataspace_id
    string    数据空间ID
  pipe_id
    string    管道ID
  pipe_name
    string    管道名称
  status
    string    **参数解释**:
    状态
    - ENABLED 启用
    - DISABLED 禁用
    
    **约束限制**
    不涉及
    **取值范围**:
    - ENABLED
    - DISABLED
    
    **默认值**
    不涉及
  type
    string    **参数解释**:
    网络类型
    - INTERNET 互联网
    - INTRANET 内联网
    
    **约束限制**
    不涉及
    **取值范围**:
    - INTERNET
    - INTRANET
    
    **默认值**
    不涉及
  access_point
    string    接入点域名信息(格式：{dataspace}.{endpoint})
  subscription
    string    订阅名称
  table_id
    string    表Id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_point": "f97e7867-5bfb-4ee7-a669-b9c3804142b5",
  "status": "enable",
  "subscription": "Subscription-ba794912-23f5-4c5d-a51d-6f1349805a6f",
  "table_id": "51933e47-5111-4b6f-b2d7-75966781da2e",
  "table_name": "s_afdasdf",
  "type": "intranet"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
