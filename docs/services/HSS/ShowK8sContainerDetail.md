# ShowK8sContainerDetail

查询容器详细信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/container/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --container_id
    required    string    query    容器ID
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowK8sContainerDetail --cli-profile=profileName --project_id=value --container_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_name
    string    服务名称
  service_username
    string    服务用户名
  service_password
    string    服务密码
  service_port_list.[N].desc
    string    服务名称
  service_port_list.[N].type
    string    **参数解释**:
    类型
    **约束限制**:
    不涉及
    **取值范围**:
      - http：http类端口
      - https：https类端口
    
    **默认取值**:
    不涉及
  service_port_list.[N].protocol
    string    默认tcp。可取值集合[tcp，udp]
  service_port_list.[N].user_port
    integer    用户端口
  service_port_list.[N].port
    integer    容器内部端口
  enable_simulate
    string    数据仿真，默认关闭。开启后将在沙箱中注入仿真数据
    - open : 开启
    - close : 关闭
  hosts
    string    沙箱域名，域名之间使用 ',' 隔开
  extra.openvpn.outside_ip
    string    映射ip
  extra.openvpn.outside_port
    string    映射端口
  extra.linux.os
    string    操作系统:
    - ubt : ubuntu
    - centos : centos
    - debian
    - redhat
    - opensuse
    - kylin
    - uos
    - euleros
  extra.rdp.proto_env
    string    协议类型:
    - 0 : 协议模拟
    - 1 : 系统模拟
  extra.rdp.system
    string    系统类型，系统模拟时使用:
    - win7 : win 7
    - win8 : win 8
    - win10 : win 10
    - win-server2012 : win-server 2012
    - win-server2016 : win-server 2016
  extra.mysql.custom_path
    string    自定义反制路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enable_simulate": "open",
  "extra": {
    "linux": {
      "os": "centos"
    },
    "mysql": {
      "custom_path": "xxx"
    },
    "openvpn": {
      "outside_ip": "xxx",
      "outside_port": "xxx"
    },
    "rdp": {
      "proto_env": "1",
      "system": "win7"
    }
  },
  "hosts": "xxx",
  "service_name": "xxx",
  "service_password": "xxx",
  "service_port_list": [
    {
      "desc": null,
      "port": 111,
      "protocol": "tcp",
      "type": "https",
      "user_port": 111
    }
  ],
  "service_username": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
