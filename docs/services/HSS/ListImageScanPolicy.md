# ListImageScanPolicy

获取扫描策略。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/scanner-policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    策略类型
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
  --global_image_type
    optional    string    query    镜像类型:
      - local：本地镜像
      - registry：仓库镜像
```

## 请求示例

```bash
hcloud HSS ListImageScanPolicy --cli-profile=profileName --project_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_all
    boolean    扫描全部镜像 | true:扫描全部镜像 false:指定镜像扫描
  enabled
    boolean    定时扫描策略开关
  scan_cycle
    integer    定时扫描周期 | 3 每三天 7 每一周 14 每两周
  scan_scope
    integer    扫描风险类型 | 0:无 0x0fffff:全部 0x0f0000:漏洞 0x00f000:基线检查 0x000f00:恶意文件 0x0000f0:敏感信息 0x00000f:软件合规
  rate_limit
    integer    扫描限速 单位：个/h | 0 不限制
  time_scope
    integer    时间范围 单位：天 | 0 全部镜像 1 3 7
  total_registry_num
    integer    镜像仓库列表总数
  registry_list.[N].is_selected
    boolean    是否已经选择
  registry_list.[N].registry_name
    string    镜像仓库名称
  registry_list.[N].registry_id
    string    镜像仓库id
  registry_list.[N].registry_type
    string    镜像仓库类型 | SwrPrivate:swr私有 SwrShared:swr共享 SwrEnterprise:swr企业 Harbor:harbor仓库 Jfrog:jfrog仓库 Other:其他仓库
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": false,
  "is_all": false,
  "rate_limit": 10,
  "registry_list": [
    {
      "is_selected": false,
      "registry_id": "id",
      "registry_name": "test1",
      "registry_type": "SwrPrivate"
    }
  ],
  "scan_cycle": 3,
  "scan_scope": 0,
  "time_scope": 1,
  "total_registry_num": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
