# UpdateSubnet

更新子网的基本信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/subnets/{{subnet_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IEC UpdateSubnet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC UpdateSubnet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "subnet": {
      "dhcp_enable": true,
      "dnsList": [
        {}
      ],
      "ipv6_enable": true,
      "name": "string",
      "pool_id": "string",
      "primary_dns": "4.4.4.4",
      "secondary_dns": " 4.4.4.4"
    }
  },
  "path": {
    "subnet_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC UpdateSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
