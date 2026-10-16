# UpdateInstance

修改实例相关信息。

- 云服务：RocketMQ（RocketMQ）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    实例的描述信息。
    **约束限制**：
    长度不超过1024的字符串。[且字符串不能包含">"与"<"，字符串首字符不能为"=","+","-","@"的全角和半角字符。](tag:hcs)
    
    \与"在json报文中属于特殊字符，如果参数值中需要显示\或者"字符，请在字符前增加转义字符\，比如\\\\或者\\"。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --enable_acl
    optional    boolean    body    **参数解释**：
    是否开启ACL访问控制。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启ACL访问控制。
    - false：不开启ACL访问控制。
    **默认取值**：
    不涉及。
  --enable_publicip
    optional    boolean    body    **参数解释**：
    是否开启公网。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：开启公网。
    - false：不开启公网。
    **默认取值**：
    不涉及。
  --enterprise_project_id
    optional    string    body    **参数解释**：
    企业项目。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --name
    optional    string    body    **参数解释**：
    实例名称。
    **约束限制**：
    由英文字符开头，只能由英文字母、数字、中划线组成，长度为4~64的字符。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --publicip_id
    optional    string    body    **参数解释**：
    实例绑定的弹性IP地址的ID。
    **约束限制**：
    以英文逗号隔开多个弹性IP地址的ID。
    如果开启了公网访问功能（即enable_publicip为true），该字段为必选。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --security_group_id
    optional    string    body    **参数解释**：
    安全组ID。
    获取方法如下：参考《虚拟私有云 API参考》，调用“查询安全组列表”接口，从响应体中获取安全组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud RocketMQ UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RocketMQ UpdateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enable_acl": true,
    "enable_publicip": true,
    "enterprise_project_id": "value",
    "name": "value",
    "publicip_id": "value",
    "security_group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RocketMQ UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
