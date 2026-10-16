# ChangePolicySwitchStatus

修改指定策略的总开关，将该策略的所有主机都打开或者关闭此策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/policy/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --enable
    required    boolean    body    **参数解释**:
    策略总开关是否开启
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --policy_name
    required    string    body    **参数解释**：
    策略名称
    **约束限制**：
    必填
    **取值范围**：
    - sp_feature：自保护策略。
    
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud HSS ChangePolicySwitchStatus --cli-profile=profileName --project_id=value --enterprise_project_id=value --enable=true --policy_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
