# ListServerAzInfo

查询可用区列表

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/availability-zones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ECS ListServerAzInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zones.[N].availability_zone_id
    string    可用区ID
  availability_zones.[N].type
    string    可用区类型
  availability_zones.[N].mode
    string    可用区模式
  availability_zones.[N].public_border_group
    string    公网边界组，网络eip类别标识，用于查找az可用的eip池
  availability_zones.[N].alias
    string    可用区别名
  availability_zones.[N].az_group_ids.[N]
    array<string>    可用区所属的AZGroup列表
  availability_zones.[N].category
    integer    可用区类型对应的子类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zone": {
    "alias": "IES_test",
    "availability_zone_id": "br-iaas-testla",
    "az_group_ids": [
      "br-iaas-testla"
    ],
    "category": 21,
    "mode": "dedicated",
    "public_border_group": "br-iaas-testla",
    "type": "Edge"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
