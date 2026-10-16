# ListServiceDescribeDetails

查询终端节点服务的概要信息， 此接口是供创建终端节点的用户来查询需要连接的终端节点服务信息。 此接口既可以方便其他用户查询到您的终端节点服务概要信息, 又可以避免您的终端节点服务的细节信息暴露给其他用户。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/vpc-endpoint-services/describe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --endpoint_service_name
    optional    string    query    终端节点服务的名称。说明：该字段和id字段必须二选一，否则会出现错误。
  --id
    optional    string    query    终端节点服务的ID，唯一标识。 说明：该字段必须和endpoint_service_name字段二选一，否则会出现错误。
```

## 请求示例

```bash
hcloud VPCEP ListServiceDescribeDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    终端节点服务的ID，唯一标识。
  service_name
    string    终端节点服务的名称。
  service_type
    string    终端节点服务类型。仅支持将用户私有服务创建为interface类型的终端节点服务。
     - gateway：由运维人员配置。用户无需创建，可直接使用。
     - interface：包括运维人员配置的云服务和用户自己创建的私有服务。
    其中，运维人员配置的云服务无需创建，用户可直接使用。
    您可以通过创建终端节点创建访问Gateway和Interface类型终端节点服务的终端节点。
  created_at
    string    终端节点服务的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  is_charge
    boolean    连接该终端节点服务的终端节点是否计费。
     - true：计费
     - false：不计费
  public_border_group
    string    终端节点对应Pool的Public Border Group信息
  enable_policy
    boolean    是否允许自定义终端节点策略。
     - false：不支持设置终端节点策略
     - true：支持设置终端节点策略
    默认为false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2018-09-17T07:28:31Z",
  "id": "9d4c1028-1336-4556-9881-b5d807c1b8a8",
  "is_charge": "true",
  "service_name": "test123",
  "service_type": "interface"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
