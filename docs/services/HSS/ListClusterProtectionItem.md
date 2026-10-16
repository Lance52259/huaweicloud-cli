# ListClusterProtectionItem

获取集群所有防护项。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/cluster-protect/protection-item`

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
```

## 请求示例

```bash
hcloud HSS ListClusterProtectionItem --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  vuls.[N]
    array<string>    VUL id
  baselines.[N].baseline_desc
    string    检查项描述
  baselines.[N].baseline_index
    string    检查项ID
  baselines.[N].baseline_type
    string    检查项类型
  malwares.[N].malware_type
    string    恶意文件类型
  images.[N].image_name
    string    镜像名称
  images.[N].image_version
    string    镜像版本
  images.[N].id
    string    ID
  clusters.[N].cluster_id
    string    集群id
  clusters.[N].cluster_name
    string    集群名称
  clusters.[N].cluster_ns.[N]
    array<string>    命名空间
  clusters.[N].cluster_labels.[N]
    array<string>    标签名
  clusters.[N].cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**:
    - k8s：原生集群。
    - cce：CCE集群。
    - ali：阿里云集群。
    - tencent：腾讯云集群。
    - azure：微软云集群。
    - aws：亚马逊集群。
    - self_built_hw：华为云自建集群。
    - self_built_idc：IDC自建集群。
  clusters.[N].protect_status
    string    **参数解释**：
    集群防护状态
    **取值范围**:
    - unprotected：未受保护。
    - plugin error：插件错误。
    - protected with policy：受策略保护。
    - deploy policy failed：部署策略失败。
    - protected without policy：无策略保护。
    - uninstall failed：卸载失败。
    - uninstall：卸载。
    - installing：正在安装。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "baselines": [
    {
      "baseline_desc": "规则：需限制/etc/ssh/sshd_config的访问权限",
      "baseline_index": "1.1",
      "baseline_type": "SSH"
    },
    {
      "baseline_desc": "规则：使用更加安全的Ciphers算法",
      "baseline_index": "1.10",
      "baseline_type": "SSH"
    }
  ],
  "clusters": [
    {
      "cluster_id": "08e932a3-a7f0-4d60-ae45-09a629eb3be7",
      "cluster_name": "test-617-rrrrrrrr",
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "441e4d05-7f90-11ee-b311-0255ac1001b2",
      "cluster_name": "ops-show-cluster-1110",
      "cluster_ns": [
        "default",
        "cgs-provider",
        "monitoring",
        "test-dasd",
        "hss",
        "ljx-test"
      ],
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "ba732ee6-3067-11ef-8743-0255ac1001b4",
      "cluster_name": "liuzhaoling-tarenwudong",
      "cluster_ns": [
        "default",
        "hss"
      ],
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "a24b6cb6-3469-11ef-846b-0255ac100b03",
      "cluster_name": "cce-lxl-0627-2",
      "protect_status": "unprotected"
    }
  ],
  "images": [
    {
      "id": "43170",
      "image_name": "anp-agent",
      "image_version": "0.0.2"
    },
    {
      "id": "17518",
      "image_name": "webshell-ljx",
      "image_version": "v1"
    }
  ],
  "malwares": [
    {
      "malware_type": "malwares"
    }
  ],
  "total_num": 2817,
  "vuls": [
    "CVE-2002-2443",
    "CVE-2005-1849",
    "CVE-2009-5155",
    "CVE-2011-2895",
    "CVE-2011-5325",
    "CVE-2012-3425",
    "CVE-2012-5630"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
