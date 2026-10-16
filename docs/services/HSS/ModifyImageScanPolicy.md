# ModifyImageScanPolicy

修改周期扫描策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/image/scanner-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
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
  --enabled
    required    boolean    body    定时扫描策略开关
  --rate_limit
    required    integer    body    扫描限速 单位：个/h | 0 不限制
  --registry_info.[N].registry_id
    required    string    body    镜像仓库Id
  --registry_info.[N].registry_name
    required    string    body    镜像仓库名称
  --registry_info.[N].registry_type
    required    string    body    镜像仓库类型 | SwrPrivate:swr私有 SwrShared:swr共享 SwrEnterprise:swr企业 Harbor:harbor仓库 Jfrog:jfrog仓库 Other:其他仓库
  --scan_cycle
    required    integer    body    定时扫描周期 | 3 每三天 7 每一周 14 每两周
  --scan_scope
    required    integer    body    扫描风险类型 | 0:无 0x7fffffff:全部 0x000f0000:漏洞 0x0000f000:基线检查 0x00000f00:恶意文件 0x000000f0:敏感信息 0x0000000f:软件合规
  --time_scope
    required    integer    body    时间范围 单位：天 | 0 全部镜像 1 3 7
```

## 请求示例

1. 执行 `hcloud HSS ModifyImageScanPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ModifyImageScanPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enabled": true,
    "rate_limit": 1,
    "registry_info": [
      {
        "registry_id": "value",
        "registry_name": "value",
        "registry_type": "value"
      }
    ],
    "scan_cycle": 1,
    "scan_scope": 1,
    "time_scope": 1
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
hcloud HSS ModifyImageScanPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
