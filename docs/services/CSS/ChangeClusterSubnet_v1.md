# ChangeClusterSubnet

该接口可以在集群创建成功后，切换集群子网，扩容等添加节点场景下使用新子网绑定新增节点。

>同VPC下的子网默认网络联通，请确保新子网与您业务系统的网络连通性。另：开启了自动创建ipv6地址的集群只支持切换到开启了ipv6的新子网。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/subnet/change`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    待切换子网的集群ID。获取方法请参见[获取集群ID](css_03_0101.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    集群ID。
    **默认取值**：
    不涉及
  --subnet_id
    required    string    body    **参数解释**：
    子网ID。
    **约束限制**：
    格式为标准的UUID格式：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    **取值范围**：
    格式为标准的UUID格式：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CSS ChangeClusterSubnet/v1 --cli-profile=profileName --project_id=value --cluster_id=value --subnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
