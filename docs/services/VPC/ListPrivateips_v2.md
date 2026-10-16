# ListPrivateips

查询指定子网下的私有IP列表。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/subnets/{{subnet_id}}/privateips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet_id
    required    string    path    私有IP所在子网的唯一标识
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源id，为空时查询第一页
```

## 请求示例

```bash
hcloud VPC ListPrivateips/v2 --cli-profile=profileName --project_id=value --subnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  privateips.[N].status
    string    私有IP的状态
     - ACTIVE：活动的
     - DOWN：不可用
  privateips.[N].id
    string    私有IP ID
  privateips.[N].subnet_id
    string    分配IP的子网标识
  privateips.[N].tenant_id
    string    项目ID
  privateips.[N].device_owner
    string    私有IP的使用者，空表示未使用
    取值范围：network:dhcp，network:router_interface_distributed，compute:xxx(xxx对应具体的az名称，例如compute:aa-bb-cc表示是被aa-bb-cc上的虚拟机使用)
    约束：此处的取值范围只是本服务支持的类型，其他类型未做标注
  privateips.[N].ip_address
    string    申请到的私有IP
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "privateips": [
    {
      "device_owner": "",
      "id": "d600542a-b231-45ed-af05-e9930cb14f78",
      "ip_address": "192.168.1.11",
      "status": "DOWN",
      "subnet_id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    },
    {
      "device_owner": "",
      "id": "d600542a-b231-45ed-af05-e9930cb14f79",
      "ip_address": "192.168.1.12",
      "status": "DOWN",
      "subnet_id": "531dec0f-3116-411b-a21b-e612e42349fd",
      "tenant_id": "8b7e35ad379141fc9df3e178bd64f55c"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
