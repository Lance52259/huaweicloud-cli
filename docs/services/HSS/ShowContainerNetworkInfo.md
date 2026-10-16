# ShowContainerNetworkInfo

查询容器集群网络的网络信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/{{cluster_id}}/network-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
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
hcloud HSS ShowContainerNetworkInfo --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mode
    string    网络模型
  vpc
    string    VPC Id
  subnet
    string    网络ID
  security_group
    string    安全组
  ipv4_cidr
    string    IPv4 服务网段
  cidrs
    string    容器网络网段
  kube_proxy_mode
    string    服务转发模式: 
      - iptables
      - ipvs
  is_support_egress
    boolean    是否支持配置egress规则: true、false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cidrs": "172.16.0.0/16",
  "ipv4_cidr": "10.247.0.0/16",
  "is_support_egress": true,
  "kube_proxy_mode": "iptables",
  "mode": "overlay_l2",
  "security_group": "d98814a4-3fce-4338-9ca5-7c0dbf263d07",
  "subnet": "61f87ddd-553e-42c2-bb4d-a85c52335b06",
  "vpc": "08b0cbf3-058d-492d-a5fe-2a74110e6e66"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
