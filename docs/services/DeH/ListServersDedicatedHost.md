# ListServersDedicatedHost

查询专属主机上已部署的云服务器信息。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/dedicated-hosts/{{dedicated_host_id}}/servers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dedicated_host_id
    required    string    path    专属主机ID。
    
    可以从专属主机控制台查询，或者通过调用查询专属主机列表API获取。
  --limit
    optional    integer    query    每个页面上显示的条目数。
  --marker
    optional    string    query    该值是上一页最后一条记录的ID。
    
    如果“marker”取值无效，将会返回“400”错误码。
```

## 请求示例

```bash
hcloud DeH ListServersDedicatedHost --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].addresses.{*}.[N].addr
    string    云服务器的vpc ip。
  servers.[N].addresses.{*}.[N].version
    integer    云服务器的vpc版本。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    扩展属性，分配IP地址方式。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    扩展属性，MAC地址。
  servers.[N].created
    string    弹性云服务器创建时间。
  servers.[N].flavor.id
    string    弹性云服务器规格ID。
  servers.[N].id
    string    弹性云服务器ID，格式为UUID。
  servers.[N].name
    string    弹性云服务器名称。
  servers.[N].status
    string    弹性云服务器状态。
    
    取值范围：ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PASSWORD、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
  servers.[N].tenant_id
    string    弹性云服务器所属租户ID，格式为UUID。
  servers.[N].updated
    string    弹性云服务器更新时间。
  servers.[N].user_id
    string    创建弹性云服务器的用户ID，格式为UUID。
  servers.[N].task_state
    string    弹性云服务器当前任务的状态。
  servers.[N].image.id
    string    弹性云服务器镜像ID。
  servers.[N].metadata.os_type
    string    弹性云服务器系统类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "addresses": {
        "68269e6e-4a27-441b-8029-35373ad50bd9": [
          {
            "addr": "192.168.0.3",
            "version": 4
          }
        ]
      },
      "created": "2012-09-07T16:56:37Z",
      "flavor": {
        "id": "1"
      },
      "id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image": {
        "id": "1ce5800a-e487-4c1b-b264-3353a39e2b4b"
      },
      "metadata": {
        "os_type": "Linux"
      },
      "name": "new-server-test",
      "status": "ACTIVE",
      "task_state": "",
      "tenant_id": "openstack",
      "updated": "2012-09-07T16:56:37Z",
      "user_id": "fake"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
