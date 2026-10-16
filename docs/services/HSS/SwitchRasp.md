# SwitchRasp

开启/关闭应用防护，选择开启的防护策略，选择需要防护的服务器，下发防护策略，可传入端口号更新防护端口，关闭防护则清空策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/rasp/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --app_status
    required    boolean    body    应用防护开关状态
  --host_id_list.[N]
    required    array<string>    body    HostId list
  --app_type
    optional    string    body    应用防护类型
  --auto_attach
    optional    boolean    body    动态防护开关状态
  --policy_id
    optional    string    body    防护策略ID
  --rasp_port_list.[N]
    optional    array<integer>    body    RASP端口列表，列表元素与host_id_list对应，app_status为true时支持生效
```

## 请求示例

1. 执行 `hcloud HSS SwitchRasp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS SwitchRasp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app_status": true,
    "app_type": "value",
    "auto_attach": true,
    "host_id_list": [
      {}
    ],
    "policy_id": "value",
    "rasp_port_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS SwitchRasp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
