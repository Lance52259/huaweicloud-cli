# ShowSwitchesStatus

获取配置开关状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/setting/switches/{{code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --code
    required    string    path    配置类型
      - malware_sample_high_detect： 恶意软件高检出模式
      - image_pay_per_scan： 镜像扫描按次计费功能开关
      - image_popup： 镜像扫描按次计费弹窗开关
      - image_free_to_pay_popup：镜像扫描功能免费转付费弹窗开关
      - display_unprotected_host：显示未防护的主机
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
hcloud HSS ShowSwitchesStatus --cli-profile=profileName --project_id=value --code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    是否开启
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
