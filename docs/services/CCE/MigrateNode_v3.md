# MigrateNode

该API用于在指定集群下迁移节点到另一集群。

>集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/operation/migrateto/{{target_cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
  --target_cluster_id
    required    string    path    **参数解释**：
    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.nodes.[N].uid
    required    string    body    **参数解释**：
    节点ID，节点ID获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.os
    required    string    body    **参数解释**：
    操作系统类型，须精确到版本号。例：Huawei Cloud EulerOS 2.0。具体支持的操作系统请参见[节点操作系统说明](node-os.xml)。
    **约束限制**：
    当指定“alpha.cce/NodeImageID”参数时，“os”参数必须和用户自定义镜像的操作系统一致。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --apiVersion
    optional    string    body    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  --kind
    optional    string    body    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    MigrateNodesTask
  --spec.extendParam.DockerLVMConfigOverride
    optional    string    body    **参数解释**：
    Docker数据盘配置项。
    
    待迁移节点的磁盘类型须和创建时一致（即“DockerLVMConfigOverride”参数中“diskType”字段的值须和创建时一致），请确保单次接口调用时批量选择的节点磁盘类型一致。
    
    默认配置示例如下：
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    **约束限制**：
    不涉及
    **取值范围**：
    包含如下字段：
      - userLV（可选）：用户空间的大小，示例格式：vgpaas/20%VG
      - userPath（可选）：用户空间挂载路径，示例格式：/home/wqt-test
      - diskType：磁盘类型，目前只有evs、hdd和ssd三种格式
      - lvType：逻辑卷的类型，目前支持linear和striped两种，示例格式：striped
      - dockerThinpool：Docker盘的空间大小，示例格式：vgpaas/60%VG
      - kubernetesLV：Kubelet空间大小，示例格式：vgpaas/20%VG
    
    **默认取值**：
    不涉及
  --spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **参数解释**：
    指定待切换目标操作系统所使用的用户镜像ID。
    > 当指定“alpha.cce/NodeImageID”参数时，“os”参数必须和用户自定义镜像的操作系统一致。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.extendParam.maxPods
    optional    integer    body    **参数解释**：
    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例。
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点可创建的最大Pod数量说明](maxPods.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为16~256。
    **默认取值**：
    不涉及
  --spec.login.removeSSHKey
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.login.removeUserPassword
    optional    boolean    body    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  --spec.login.sshKey
    optional    string    body    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --spec.login.userPassword.password
    optional    string    body    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  --spec.login.userPassword.username
    optional    string    body    登录帐号，默认为“root”
  --spec.runtime.name
    optional    string    body    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  --spec.runtime.runtimeClass
    optional    string    body    **参数解释**：
    容器运行时子类别。
    **约束限制**：
    仅CCE Turbo集群下弹性云服务器-物理机类型节点且上级运行时为containerd场景支持使用安全运行时。
    **取值范围**：
    - runc: 普通运行时。
    - kata: 安全运行时，需配套c6、c7系列弹性云服务器-物理机，支持的操作系统为EulerOS 2.10。
    - kuasar-vmm: 安全运行时v2，支持kc2、ki2、c7、ac8h系列弹性服务器-物理机，配套操作系统为HCE 2.0，集群版本需为v1.28.15-r70、v1.29.15-r30、v1.30.14-r30、v1.31.10-r30、v1.32.6-r30、v1.33.5-r20或以上版本。
    
    **默认取值**：
    runc
  --spec.serverConfig.rootVolume.cmkID
    optional    string    body    **参数解释**:
    用户主密钥ID。
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)](tag:hws)
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/intl/zh-cn/api-dew/ListKeys.html)](tag:hws_hk)
    
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    默认为空，表示云硬盘不加密。
  --status.jobID
    optional    string    body    **参数解释**：
    任务ID，供调用者查询任务进度。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE MigrateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE MigrateNode/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apiVersion": "value",
    "kind": "value",
    "spec": {
      "extendParam": {
        "DockerLVMConfigOverride": "value",
        "alpha": {
          "cce/NodeImageID": "value",
          "cce/postInstall": "value",
          "cce/preInstall": "value"
        },
        "maxPods": 1
      },
      "login": {
        "removeSSHKey": true,
        "removeUserPassword": true,
        "sshKey": "value",
        "userPassword": {
          "password": "value",
          "username": "value"
        }
      },
      "nodes": [
        {
          "uid": "value"
        }
      ],
      "os": "value",
      "runtime": {
        "name": "value",
        "runtimeClass": "value"
      },
      "serverConfig": {
        "rootVolume": {
          "cmkID": "value"
        }
      }
    },
    "status": {
      "jobID": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "target_cluster_id": "value"
  }
}
```

```bash
hcloud CCE MigrateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apiVersion
    string    **参数解释**：
    API版本
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    v3
  kind
    string    **参数解释**：
    API类型
    **约束限制**：
    固定值，不允许修改
    **取值范围**：
    不涉及
    **默认取值**：
    MigrateNodesTask
  spec.os
    string    **参数解释**：
    操作系统类型，须精确到版本号。例：Huawei Cloud EulerOS 2.0。具体支持的操作系统请参见[节点操作系统说明](node-os.xml)。
    **约束限制**：
    当指定“alpha.cce/NodeImageID”参数时，“os”参数必须和用户自定义镜像的操作系统一致。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.maxPods
    integer    **参数解释**：
    节点最大允许创建的实例数(Pod)，该数量包含系统默认实例。
    该设置的目的为防止节点因管理过多实例而负载过重，请根据您的业务需要进行设置。
    节点可以创建多少个Pod，受多个参数影响，具体请参见[节点可创建的最大Pod数量说明](maxPods.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为16~256。
    **默认取值**：
    不涉及
  spec.extendParam.DockerLVMConfigOverride
    string    **参数解释**：
    Docker数据盘配置项。
    
    待迁移节点的磁盘类型须和创建时一致（即“DockerLVMConfigOverride”参数中“diskType”字段的值须和创建时一致），请确保单次接口调用时批量选择的节点磁盘类型一致。
    
    默认配置示例如下：
    
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear"
    ```
    
    **约束限制**：
    不涉及
    **取值范围**：
    包含如下字段：
      - userLV（可选）：用户空间的大小，示例格式：vgpaas/20%VG
      - userPath（可选）：用户空间挂载路径，示例格式：/home/wqt-test
      - diskType：磁盘类型，目前只有evs、hdd和ssd三种格式
      - lvType：逻辑卷的类型，目前支持linear和striped两种，示例格式：striped
      - dockerThinpool：Docker盘的空间大小，示例格式：vgpaas/60%VG
      - kubernetesLV：Kubelet空间大小，示例格式：vgpaas/20%VG
    
    **默认取值**：
    不涉及
  spec.extendParam.alpha.cce/preInstall
    string    **参数解释**：
    安装前执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.alpha.cce/postInstall
    string    **参数解释**：
    安装后执行脚本。
    **约束限制**：
    安装前/后执行脚本统一计算字符，转码后的字符总数不能超过10240。
    输入的值需要经过Base64编码，方法如下：
      ```
      echo -n "待编码内容" | base64
      ```
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.extendParam.alpha.cce/NodeImageID
    string    **参数解释**：
    指定待切换目标操作系统所使用的用户镜像ID。
    > 当指定“alpha.cce/NodeImageID”参数时，“os”参数必须和用户自定义镜像的操作系统一致。
    
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.login.sshKey
    string    **参数解释**：
    选择密钥对方式登录时的密钥对名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  spec.login.userPassword.username
    string    登录帐号，默认为“root”
  spec.login.userPassword.password
    string    登录密码，若创建节点通过用户名密码方式，即使用该字段，则响应体中该字段作屏蔽展示。
    密码复杂度要求：
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?~#*）中的三种。
    - 密码不能包含用户名或用户名的逆序。
    创建节点时password字段需要加盐加密，具体方法请参见[创建节点时password字段加盐加密](add-salt.xml)。
  spec.login.removeUserPassword
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密码方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置userPassword
    **取值范围**：
    不涉及
    **默认取值**：
    false
  spec.login.removeSSHKey
    boolean    **参数解释**：
    更新节点池时，移除当前节点池密钥对方式登录的配置
    **约束限制**：
    仅更新节点池场景支持该参数，设置为true时不允许设置sshKey
    **取值范围**：
    不涉及
    **默认取值**：
    false
  spec.runtime.name
    string    容器运行时，默认场景：
    - v1.25以下集群：默认为"docker"
    - v1.25及以上集群，随操作系统变化，默认的容器运行时不同：操作系统为EulerOS 2.5[、EulerOS 2.8](tag:hws,hws_hk)的节点默认为"docker"，其余操作系统的节点默认为"containerd"
  spec.runtime.runtimeClass
    string    **参数解释**：
    容器运行时子类别。
    **约束限制**：
    仅CCE Turbo集群下弹性云服务器-物理机类型节点且上级运行时为containerd场景支持使用安全运行时。
    **取值范围**：
    - runc: 普通运行时。
    - kata: 安全运行时，需配套c6、c7系列弹性云服务器-物理机，支持的操作系统为EulerOS 2.10。
    - kuasar-vmm: 安全运行时v2，支持kc2、ki2、c7、ac8h系列弹性服务器-物理机，配套操作系统为HCE 2.0，集群版本需为v1.28.15-r70、v1.29.15-r30、v1.30.14-r30、v1.31.10-r30、v1.32.6-r30、v1.33.5-r20或以上版本。
    
    **默认取值**：
    runc
  spec.serverConfig.rootVolume.cmkID
    string    **参数解释**:
    用户主密钥ID。
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)](tag:hws)
    [> 获取密钥ID的方法请参考：[查询密钥列表](https://support.huaweicloud.com/intl/zh-cn/api-dew/ListKeys.html)](tag:hws_hk)
    
    **约束限制**:
    不涉及
    **取值范围**:
    不涉及
    **默认取值**:
    默认为空，表示云硬盘不加密。
  spec.nodes.[N].uid
    string    **参数解释**：
    节点ID，节点ID获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  status.jobID
    string    **参数解释**：
    任务ID，供调用者查询任务进度。获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3",
  "kind": "MigrateNodesTask",
  "spec": {
    "login": {
      "sshKey": "KeyPair-001"
    },
    "nodes": [
      {
        "uid": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      },
      {
        "uid": "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy"
      }
    ],
    "os": "EulerOS 2.5",
    "runtime": {
      "name": "docker"
    },
    "serverConfig": {
      "rootVolume": {
        "cmkID": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      }
    }
  },
  "status": {
    "jobID": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
