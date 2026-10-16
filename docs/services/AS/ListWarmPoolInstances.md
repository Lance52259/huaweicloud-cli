# ListWarmPoolInstances

查询暖池内实例信息

- 云服务：AS（AS）
- 接口版本：v1
- 请求方式：`GET /autoscaling-api/{{project_id}}/scaling-groups/{{scaling_group_id}}/warm-pool-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --scaling_group_id
    required    string    path    伸缩组ID
  --limit
    optional    integer    query    查询的记录条数，不传默认20，最大可传入100
  --marker
    optional    string    query    查询暖池实例的分页marker
```

## 请求示例

```bash
hcloud AS ListWarmPoolInstances --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.next_marker
    string    下一页的marker
  warm_pool_instances.[N].id
    string    暖池实例ID
  warm_pool_instances.[N].instance_id
    string    对应的虚拟机ID
  warm_pool_instances.[N].name
    string    暖池实例的名称
  warm_pool_instances.[N].status
    string    暖池实例的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "next_marker": "xxxx"
  },
  "warm_pool_instances": [
    {
      "id": "xxxx",
      "instance_id": "xxxxx",
      "name": "xxxx",
      "status": "PENDING"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
