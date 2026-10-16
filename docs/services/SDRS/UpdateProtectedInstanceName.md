# UpdateProtectedInstanceName

更新某一个保护实例的名称。

- 云服务：SDRS（SDRS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/protected-instances/{{protected_instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protected_instance_id
    required    string    path    保护实例的ID。
  --protected_instance.name
    required    string    body    保护实例的名称。最大支持长度为64个字节。只包含中文字符、英文字母（a～ｚ、Ａ～Ｚ）、数字（０~９）、小数点（．）、下划线（_）、中划线（-）。
```

## 请求示例

```bash
hcloud SDRS UpdateProtectedInstanceName --cli-profile=profileName --project_id=value --protected_instance_id=value --protected_instance.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  protected_instance.id
    string    保护实例的ID。
  protected_instance.name
    string    保护实例的名称。
  protected_instance.description
    string    保护实例的描述。
  protected_instance.status
    string    保护实例的状态。
  protected_instance.source_server
    string    生产站点云服务器ID。
  protected_instance.target_server
    string    容灾站点云服务器ID。
  protected_instance.server_group_id
    string    保护组的ID。
  protected_instance.created_at
    string    创建时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  protected_instance.updated_at
    string    更新时间。默认格式为："yyyy-MM-dd HH:mm:ss.SSS"，例："2019-04-01 12:00:00.000"。
  protected_instance.metadata.__system__frozen
    string    保护实例元数据中资源冻结的字段。
    true：表示资源被冻结。
    空：表示资源没有被冻结。
  protected_instance.attachment.[N].replication
    string    复制对ID。
  protected_instance.attachment.[N].device
    string    挂载点。
  protected_instance.tags.[N].key
    string    键。同一资源的key值不能重复。最大长度为36个UNICODE字符。key不能为空，不允许为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”键。不能为空。对于同一资源键值唯一。
  protected_instance.tags.[N].value
    string    值。最大长度为43个UNICODE字符。value不能为空，可以为空字符串。不能包含以下字符：非打印字符ASCII(0-31)特殊字符“*”,“<”,“>”,“\”,“=”,“,”,“|”,“/”。长度不超过43个字符。
  protected_instance.progress
    integer    保护实例的同步进度。单位：百分比（%）。
  protected_instance.priority_station
    string    标识保护实例所在保护组的当前生产站点可用区。source：表示当前生产站点可用区为保护组source_availability_zone的值。target：表示当前生产站点可用区为保护组的target_availability_zone的值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "protected_instance": {
    "attachment": [
      {
        "device": "/dev/vda",
        "replication": "6568f7c4-0510-4f39-929d-8ffccbd4fd47"
      }
    ],
    "created_at": "2018-05-02 22:43:03.0",
    "description": "_sdrs_protected_instance",
    "id": "00000000632302f501632305f63c000e",
    "metadata": {},
    "name": "test_protected_instance_name",
    "priority_station": "target",
    "progress": 0,
    "server_group_id": "00000000632302f501632305ac75000a",
    "source_server": "5597a320-7a36-4462-9f85-a0d01edfb416",
    "status": "available",
    "tags": [
      {
        "key": "aaaaaaa",
        "value": "01234567889"
      },
      {
        "key": "ffffff",
        "value": "dddd"
      }
    ],
    "target_server": "e37ed7de-bd76-4189-8445-be747205322d",
    "updated_at": "2018-05-02 22:47:27.0"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
