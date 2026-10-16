# UpdateSubnet

更新子网的基本信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/subnets/{{subnet_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnet_id
    required    string    path    子网ID。
  --subnet.dhcp_enable
    optional    boolean    body    子网是否开启dhcp功能
    
    取值范围：true（开启），false（关闭）
    
    约束：不填时默认为true。当设置为false时，会导致新创建的实例无法获取IP地址，cloudinit无法注入帐号密码，请谨慎操作。
  --subnet.dnsList.[N]
    optional    array<string>    body    子网dns服务器地址的集合；如果想使用两个以上dns服务器，请使用该字段。
    
    约束：是子网dns服务器地址1跟子网dns服务器地址2的合集的父集
  --subnet.ipv6_enable
    optional    boolean    body    是否创建IPv6子网
    
    取值范围：
     - true：开启
     - false：关闭
    
    约束：
      1、若该字段为true，则pool_id字段必填；若该字段为false，则pool_id字段不生效。
      2、子网开启IPv6后不支持关闭。
  --subnet.name
    optional    string    body    子网名称
    
    取值范围：0-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --subnet.pool_id
    optional    string    body    IPv6线路ID。
  --subnet.primary_dns
    optional    string    body    子网dns服务器地址1
    
    约束：ip格式
  --subnet.secondary_dns
    optional    string    body    子网dns服务器地址2
    
    约束：ip格式
```

## 请求示例

1. 执行 `hcloud IEC UpdateSubnet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC UpdateSubnet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnet": {
      "dhcp_enable": true,
      "dnsList": [
        {}
      ],
      "ipv6_enable": true,
      "name": "value",
      "pool_id": "value",
      "primary_dns": "value",
      "secondary_dns": "value"
    }
  },
  "path": {
    "subnet_id": "value"
  }
}
```

```bash
hcloud IEC UpdateSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnet.id
    string    子网ID
  subnet.status
    string    子网的状态
    
    取值范围：
    - ACTIVE：表示子网已挂载到ROUTER上
    - UNKNOWN：表示子网还未挂载到ROUTER上
    - ERROR：表示子网状态故障
  subnet.ipv6_enable
    boolean    是否开启IPv6
  subnet.neutron_subnet_id_v6
    string    对应IPv6子网（OpenStack Neutron接口）id，如果子网为IPv4子网，则不返回此参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnet": {
    "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
    "status": "ACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
