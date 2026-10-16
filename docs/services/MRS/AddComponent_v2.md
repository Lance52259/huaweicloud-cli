# AddComponent

集群添加组件

- 云服务：MRS（MRS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/clusters/{{cluster_id}}/components`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID。获取方法，请参见[获取集群ID](https://support.huaweicloud.com/api-mrs/mrs_02_9001.html)。
  --components_install_mode.[N].component
    required    string    body    组件名称
  --components_install_mode.[N].node_groups.[N].assigned_roles.[N]
    required    array<string>    body    角色部署信息。
    可以指定节点组中部署的角色，该参数是一个字符串数组，每个字符串表示一个角色表达式。
    角色表达式定义：
    - 当该角色在节点组所有节点部署时： {role name}，如“DataNode”。
    - 当该角色在节点组指定下标节点部署时：{role name}:{index1},{index2}…,{indexN}，如“NameNode:1,2”，下标从1开始计数。
    - 部分角色支持多实例部署（即在一个节点部署多个同角色的实例）：{role name}[{instance count}]，如“EsNode[9]”，多实例部署不需要指定角色位置，默认在节点组所有节点部署多个实例
    可选的角色请参考[MRS支持的角色与组件对应表](https://support.huaweicloud.com/api-mrs/mrs_02_0106.html)。
  --components_install_mode.[N].node_groups.[N].name
    required    string    body    节点组名称
  --components_install_mode.[N].component_default_password
    optional    string    body    配置组件default用户密码，该密码用于ClickHouse组件人机用户连接使用。
    - 密码长度应在8～26个字符之间
    - 不能与用户名或者倒序用户名相同
    - 必须包含如下4种字符的组合
    - 至少一个小写字母
    - 至少一个大写字母
    - 至少一个数字
    - 至少一个特殊字符：!@$%^-_=+[{}]:,./?
  --components_install_mode.[N].component_user_password
    optional    string    body    配置组件用户密码，该密码用于ClickHouse组件机机用户连接使用。
    - 密码长度应在8～26个字符之间
    - 不能与用户名或者倒序用户名相同
    - 必须包含如下4种字符的组合
    - 至少一个小写字母
    - 至少一个大写字母
    - 至少一个数字
    - 至少一个特殊字符：!@$%^-_=+[{}]:,./?
```

## 请求示例

1. 执行 `hcloud MRS AddComponent/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MRS AddComponent/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "components_install_mode": [
      {
        "component": "value",
        "component_default_password": "value",
        "component_user_password": "value",
        "node_groups": [
          {
            "assigned_roles": [
              {}
            ],
            "name": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS AddComponent/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    更新映射请求操作结果，succeeded为操作成功，failed为操作失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "succeeded"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
