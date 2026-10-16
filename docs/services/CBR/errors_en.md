# CBR (CBR) Error Codes

This file is the model error code table for all operations of the service CBR. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| BackupService.0001 |  | No resource is available for backup. | Confirm whether the resource is backup or contact technical support. |
| BackupService.1011 |  | The destination project does not support replication. | Please contact technical support. |
| BackupService.1012 |  | The maximum number of backup replicas has been reached. | Please check whether the number of resource replication has reached the upper limit. |
| BackupService.2001 |  | Restoration cannot be executed because the size of the disk on the server is smaller than the backup size. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2002 |  | The resource is being backed up. Restore the resource after the backup is complete. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2003 |  | Restoration to a different server is not allowed. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2004 |  | Backup replicas cannot be used for restoration. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2005 |  | Restoration is not allowed in the current backup status. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2006 |  | An ECS backup cannot be restored to a BMS. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2007 |  | A terminated ECS cannot be restored. | Please confirm that the ecs can be backed up again. |
| BackupService.2008 |  | Restoration is not allowed in the current ECS status. | Please confirm the status of ecs. |
| BackupService.2009 |  | Restoration is not allowed in the current disk type. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.2010 |  | The resource is being restored. | Try again after the resource is restored. |
| BackupService.2011 |  | Restoration is not allowed in the current disk status. | Please confirm the volume status. |
| BackupService.2012 |  | Restoration of some disks is not allowed. | Please contact technical support. |
| BackupService.2013 |  | Backup data of a data disk cannot be restored to a system disk. | Please specify the specific operation limits and use the lawful recovery parameters. |
| BackupService.2014 |  | A BMS backup cannot be restored to an ECS. | Please select the correct backup for recovery. |
| BackupService.2015 |  | Restoration is not allowed between different architectures. | Please select the correct architecture for recovery. |
| BackupService.4002 |  | Migration failed. | Try again. If the problem persists, contact technical support. |
| BackupService.4003 |  | Migrated tenants cannot use CSBS and VBS. | Please use the new service. |
| BackupService.6001 |  | The maximum number of this type of policies has been reached. | Please contact technical support. |
| BackupService.6003 |  | The destination region cannot be changed because the policy has been applied to a replication vault. | Please retry the replication repository. |
| BackupService.6100 |  | The maximum number of vault resources has been reached. | Create the repository properly and bind the unbound resources to the new repository. |
| BackupService.6101 |  | Invalid vault capacity. | Please specify the specific operation limits and use the legitimate repository parameters. |
| BackupService.6102 |  | The vault does not support this resource type. | Please specify the specific operation limits and use the legal repository type. |
| BackupService.6103 |  | The resource has been associated with a vault. | Please specify the specific operation limits and use the legal resource parameters. |
| BackupService.6104 |  | Duplicate vault resources. | Please specify the specific operation limits and use the legal resource parameters. |
| BackupService.6106 |  | The vault already exists. | Please specify the specific operation limits and use the legitimate repository parameters. |
| BackupService.6107 |  | Vault capacity expansion failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6108 |  | New resources cannot be associated with the vault. | Please try again, if still not solved, please contact technical support. |
| BackupService.6109 |  | The bill does not exist. | Please contact technical support. |
| BackupService.6110 |  | The vault cannot be updated. | Please try again, if still not solved, please contact technical support. |
| BackupService.6111 |  | The vault cannot be deleted. | Please try again, if still not solved, please contact technical support. |
| BackupService.6112 |  | Invalid vault status. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.6113 |  | Backup is not allowed in the current vault status. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.6114 |  | The used capacity of the vault exceeds the maximum capacity. | Please use the repository legally. |
| BackupService.6115 |  | Failed to delete the backups of vault resources. | Please try again, if still not solved, please contact technical support. |
| BackupService.6116 |  | Unsupported resource type. | Please use the legal protect type. |
| BackupService.6117 |  | Unknown policy type. | Please use the legal type of the type. |
| BackupService.6118 |  | Failed to check the destination vault. | Please try again, if still not solved, please contact technical support. |
| BackupService.6119 |  | The destination vault does not support replication. | Please confirm whether the target end repository supports replication. |
| BackupService.6120 |  | The destination vault does not exist. | Please confirm whether the destination repository exists. |
| BackupService.6121 |  | Vault deletion failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6122 |  | The resource type does not support replication. | Please confirm that the resource type can replicate. |
| BackupService.6123 |  | Capacity expansion failed. There may be unprocessed capacity expansion orders or capacity expansion is in progress. | Please try again, if still not solved, please contact technical support. |
| BackupService.6124 |  | Backup is not allowed for the current type of vaults. | Please use different types of repositories properly. |
| BackupService.6125 |  | A backup task is in progress. | Please wait for the last backup task to perform the backup operation. |
| BackupService.6126 |  | Database backup is not allowed for this vault. | Please use different types of repositories properly. |
| BackupService.6127 |  | This policy cannot be applied to this vault. | Please use different types of repositories properly. |
| BackupService.6128 |  | Replication is not allowed for the current type of vaults. | Use a reasonable repository for replication. |
| BackupService.6129 |  | The maximum capacity of the destination vault has been reached. | Please expand the capacity of the target repository and do this operation |
| BackupService.6130 |  | The vault is being replicated. | Try again after the vault replication is complete. |
| BackupService.6131 |  | The traffic record does not exist. | Please contact technical support. |
| BackupService.6133 |  | The maximum number of vaults has been reached. | For specific reasons please contact technical support. |
| BackupService.6134 |  | Resources are being removed from the vault. | Try again after the disassociation is complete. |
| BackupService.6135 |  | The resource does not exist in the vault. | Please confirm whether the resource is bound to the repository. |
| BackupService.6136 |  | Backup policies cannot be applied with hybrid cloud backup vaults. | Please contact technical support. |
| BackupService.6140 |  | An encrypted disk cannot be specified as a system disk. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6141 |  | A SCSI disk cannot be specified as a system disk. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6142 |  | Maximum capacities of all vaults have been reached. | Please expand the operation. |
| BackupService.6201 |  | The backup cannot be deleted. | Please try again, if still not solved, please contact technical support. |
| BackupService.6202 |  | Backups can be used for restoration only when the vault status is Available. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.6203 |  | Performing backups. | Repeat the backup after the backup task is complete. |
| BackupService.6204 |  | The backup cannot be deleted because it has been used to create an image. | Please delete the corresponding mirror and delete the backup. |
| BackupService.6205 |  | The resource has backups in the old service. | For specific reasons please contact technical support. |
| BackupService.6215 |  | Backup is not allowed in the current resource status. | Please confirm whether the resource state supports backup |
| BackupService.6216 |  | The backup cannot be deleted because it is in use. | Retry deletion when the backup is not in use. |
| BackupService.6220 |  | Automatic backups in locked vaults cannot be manually deleted. | Automatic backups in locked vaults cannot be manually deleted. |
| BackupService.6300 |  | The resource type and backup provider do not match. | For specific reasons please contact technical support. |
| BackupService.6301 |  | Invalid backup provider ID. | Please use the legal provider_idid. |
| BackupService.6400 |  | Bucket creation failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6401 |  | Failed to set the bucket quota. | Please try again, if still not solved, please contact technical support. |
| BackupService.6403 |  | Failed to obtain bucket storage information. | Please try again, if still not solved, please contact technical support. |
| BackupService.6404 |  | Bucket deletion failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6405 |  | Bucket object deletion failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6406 |  | Failed to list bucket objects. | Please try again, if still not solved, please contact technical support. |
| BackupService.6407 |  | Failed to set the bucket ACL. | Please try again, if still not solved, please contact technical support. |
| BackupService.6408 |  | Failed to set the bucket policy. | Please try again, if still not solved, please contact technical support. |
| BackupService.6600 |  | The maximum number of tags has been reached for the resource. | Please delete some of the resources and retry them. |
| BackupService.6700 |  | Only cloud server backups can be shared. | Use the cloud server backup to share. |
| BackupService.6701 |  | The maximum number of backups that can be shared has been reached. | Please confirm whether the backup Shared number exceeds the limit. |
| BackupService.6702 |  | Only backups in the Available status can be shared. | Use the available backups to share. |
| BackupService.6703 |  | The backup has been shared. | Please confirm whether the backup has been Shared to the member. |
| BackupService.6704 |  | Invalid project ID of the tenant for sharing. | Use the correct project id to share. |
| BackupService.6706 |  | Invalid update parameter value for the share member. | Please confirm whether the update parameter is correct. |
| BackupService.6707 |  | Backup sharing is not allowed. | Please confirm whether backup and sharing is supported. |
| BackupService.6708 |  | Failed to update the status of a share member. | Please contact technical support. |
| BackupService.6709 |  | Backup sharing is not allowed for cloud servers using encrypted disks. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6710 |  | The shared backup has been used to register an image. | The Shared backup has registered image, please delete the image first. |
| BackupService.6711 |  | Shared backup deletion failed. | Please contact technical support. |
| BackupService.6712 |  | Backup sharing is not allowed in the current vault status. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6713 |  | The type of the vault accepting the shared backup and the backup resource type are different. | Use the same type of repository and backup resources. |
| BackupService.6714 |  | A shared backup cannot be shared to the same member again. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7001 |  | DESS disks cannot be backed up. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7002 |  | SCSI disks cannot be backed up. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7003 |  | Backup is not allowed in the current disk status. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7004 |  | Backup or restoration is not allowed for this disk. | Please contact technical support. |
| BackupService.7005 |  | The disk has been associated with VBS. | Please uninstall the disk from the old cloud hard disk backup service and mount it to the repository. |
| BackupService.7006 |  | The disk already exists in the vault. | Please uninstall the disk from the repository for this operation. |
| BackupService.7007 |  | A disk created a long time ago cannot be backed up. | Please replace the volume and execute the backup. |
| BackupService.7008 |  | Disks at the disaster recovery site cannot be restored. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7101 |  | Backup is not allowed in the current server status. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7102 |  | The server has stopped. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7103 |  | The server cannot be backed up. | For specific reasons please contact technical support. |
| BackupService.7104 |  | Backup is not allowed for servers using SCSI disks. | Remove the SCSI type disk to rebackup. |
| BackupService.7105 |  | Inconsistent disk backends. | Please contact technical support. |
| BackupService.7106 |  | Shared disks cannot be backed up. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7107 |  | The maximum number of shared disks has been reached. | Exclude the Shared type of disk back back. |
| BackupService.7108 |  | Backup is not allowed for servers containing no disks. | Please file the disk to the server for backup. |
| BackupService.7109 |  | BMSs cannot be backed up. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7110 |  | The resource type and provider ID do not match. | Please use the legal provider_idid. |
| BackupService.7111 |  | Backup is not allowed for servers using DESS disks. | Remove the dess type disk to rebackup. |
| BackupService.7112 |  | The server has been associated with CSBS. | Remove the cloud server from the old cloud server backup service and mount it to the repository. |
| BackupService.7113 |  | BMS local disks cannot be backed up. | Please exclude the local disk and rebackup. |
| BackupService.7114 |  | Restoration to the source server running a different operating system is not allowed. | Please specify the specific operation limits and use the lawful recovery parameters. |
| BackupService.7115 |  | The backup server and the destination server to be restored have different types. | Please specify the specific operation limits and use the lawful recovery parameters. |
| BackupService.7116 |  | The server has been associated with the vault. | Please uninstall the cloud server from the repository and do this again. |
| BackupService.7117 |  | Restoration is not allowed for disaster recovery site servers. | Please specify the specific operation limits and use the lawful recovery parameters. |
| BackupService.7200 |  | Cloud databases are being backed up. | Try again after the cloud database backup is complete. |
| BackupService.7201 |  | The disk is not attached to any server. | Please confirm the retry. |
| BackupService.7204 |  | The snapshot and disk do not match. | Please confirm the retry. |
| BackupService.7300 |  | The vault does not support synchronization. | Please confirm whether the repository type supports synchronization. |
| BackupService.7301 |  | The vault is not empty. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7302 |  | Backups are being synchronized. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7303 |  | The maximum number of vaults has been reached. | Please contact technical support |
| BackupService.7501 |  | SFS Turbo file systems are being backed up. | Try again after the SFS Turbo backup is complete. |
| BackupService.7502 |  | Backup is not allowed in the current status of the SFS Turbo file system. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7503 |  | Backup is not allowed in the current sub-status of the SFS Turbo file system. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7504 |  | Failed to freeze the SFS Turbo file system. | Try again. If the problem persists, contact technical support. |
| BackupService.7505 |  | Failed to unfreeze the SFS Turbo file system. | Try again. If the problem persists, contact technical support. |
| BackupService.7506 |  | Failed to execute tasks of the SFS Turbo file system. | Try again. If the problem persists, contact technical support. |
| BackupService.7507 |  | Restoration is not allowed because the SFS Turbo file system is different from when it is backed up. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7508 |  | SFS Turbo file system pre-restoration failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.7509 |  | SFS Turbo file system restoration failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.7510 |  | SFS Turbo backups can only be restored to original SFS Turbo file systems. | Please return to the original elastic file system. |
| BackupService.7511 |  | Restoration is not allowed in the current status of the SFS Turbo file system. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.8300 |  | Insufficient snapshot quota. | Please try again. |
| BackupService.9900 |  | Parameter verification failed. | Please use the legitimate parameters. |
| BackupService.8600 |  | Not authenticated. | Please certify the real name. |
| BackupService.4001 |  | The migration record does not exist. | Please provide the correct migration record idl. |
| BackupService.6000 |  | The policy does not exist. | Please confirm whether the policy exists. |
| BackupService.6002 |  | The vault is not applied with the policy. | Please set up the backup policy for the repository |
| BackupService.6105 |  | The vault does not exist. | Please specify the specific operation limits and use the legitimate repository parameters. |
| BackupService.6200 |  | The backup does not exist. | Please confirm whether the backup exists. |
| BackupService.6217 |  | The backup restore point does not exist. | Please confirm whether the reduction point exists. |
| BackupService.6302 |  | The resource does not exist. | Please confirm the query content. |
| BackupService.6402 |  | The bucket is not empty. | Please empty the bucket (delete backup and backup plan) |
| BackupService.6500 |  | The operation log does not exist. | Please confirm whether the operation task exists. |
| BackupService.6501 |  | The task does not exist. | Please confirm whether the task exists. |
| BackupService.6601 |  | The key does not exist. | Please enter the correct key name. |
| BackupService.6705 |  | The share member does not exist. | Please confirm whether the backup Shared member exists. |
| BackupService.7000 |  | The disk does not exist. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.7100 |  | The server does not exist. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.7202 |  | Failed to obtain the snapshot. | Please confirm the query parameter. |
| BackupService.7500 |  | The SFS Turbo file system does not exist. | Please confirm whether the file system exists. |
| BackupService.0002 |  | Resources are being backed up. | Try again after the resource backup is complete. |
| BackupService.1001 |  | Replication is not allowed in the current backup status. | Please check whether the backup state supports replication. |
| BackupService.1002 |  | Replication is not allowed for the current type of backups. | Please confirm that the image type is backup or sync. |
| BackupService.1003 |  | Replication is not allowed because the backup source is not an ECS. | Please confirm that the current backup server is the elastic cloud server. |
| BackupService.1004 |  | Replication is not allowed because the source server of the backup does not contain any system disk. | Please confirm that the current server contains the system disk. |
| BackupService.1005 |  | The destination region does not support replication. | Please do do the current area support replication. |
| BackupService.1006 |  | Failed to import the backup replica. | Contact technical support. |
| BackupService.1007 |  | Replication is not allowed because the system cannot identify whether the backup has been replicated to the destination region. | Try again. If the problem persists, contact technical support. |
| BackupService.1008 |  | Replication is not allowed because the system cannot detect the destination vault. | Try again. If the problem persists, contact technical support. |
| BackupService.1009 |  | The backup is being replicated or has been replicated to the destination region. | Please confirm whether the target domain replication has existed. |
| BackupService.1013 |  | Replication is not allowed because the resource of the backup does not contain a system disk. | Select other backup for replication. |
| BackupService.4004 |  | Failed to clean up data. | Try again. If the problem persists, contact technical support. |
| BackupService.4005 |  | Failed to check the destination vault. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.4006 |  | Failed to migrate the backup in an intermediate status. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.4007 |  | Failed to check the migration progress of other regions. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.6132 |  | Vault creation failed. | Please try again, if still not solved, please contact technical support. |
| BackupService.6137 |  | One disk on cloud servers cannot be backed up in multiple vaults. | Please do not select the same scroll under the cloud server to bind to different repositories |
| BackupService.6138 |  | Failed to obtain language preferences from CBC. | Only in Chinese and English. |
| BackupService.6139 |  | Failed to obtain xdomain_type. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.6207 |  | This type of backups cannot be used to create images. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6208 |  | Image creation is not allowed in the current backup status. | Please wait a while to try again or contact huawei's cloud service technology support. |
| BackupService.6209 |  | The backup does not contain the system disk data and cannot be used to create an image. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6210 |  | The image is already registered with the backup and cannot be registered again. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6211 |  | An image has been created using the backup. | Please specify the operation constraint and operate according to the constraint. |
| BackupService.6212 |  | Image creation failed. | Please contact technical support. |
| BackupService.6213 |  | The backup and the image do not match. | Please contact technical support. |
| BackupService.6214 |  | Failed to deregister the image. | Please contact technical support. |
| BackupService.7009 |  | The disk backup is being lazyloaded after deleted. | Please perform this operation in the right state and specify the specific operation constraints. |
| BackupService.8400 |  | Failed to obtain the product from CBC. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.9910 |  | Unknown error. | For specific reasons please contact technical support. |
| BackupService.9998 |  | Authentication failed. | Confirm user information. |
| BackupService.2016 |  | OS mismatch detected between the backup and the target VM. | Contact technical support. |
| BackupService.2017 |  | Servers created from ISO images do not support backup or restoration. | Contact technical support. |
| BackupService.4022 |  | A policy has been applied to the vault. No other policy can be applied. | Disassociate the policy from the vault and try again. |
| BackupService.6143 |  | Yearly/Monthly vaults do not support automatic capacity expansion. | Change the payment method and try again.. |
| BackupService.6144 |  | Migration is allowed only between two available vaults. | Ensure that the source and destination vaults are available. |
| BackupService.6145 |  | Migration is allowed only between two vaults of the same type. | Use the vaults of the same type for migration. |
| BackupService.6146 |  | Insufficient capacity in the destination vault. | Check the target vault capacity. |
| BackupService.6147 |  | The resources to be migrated are not associated with the current vault. | Check the resource ID in the request |
| BackupService.6148 |  | A task is running for the source or destination vault. | Try again after the task is complete. |
| BackupService.6149 |  | Resources cannot be migrated from or to replication vaults. | Check the vault type. |
| BackupService.6150 |  | Insufficient account balance. Top up your account. | Go to Billing Center to top up your account and try again. |
| BackupService.6151 |  | For security reasons, your account has been restricted from purchasing some pay-per-use cloud service resources in accordance with the <i class="+ topic/ph hi-d/i " id="i1655413464371">Huawei Cloud Customer Agreement》. If you have any questions, contact customer service. | Switch account purchase |
| BackupService.6153 |  | Locked vaults cannot be deleted. | Contact technical support. |
| BackupService.6154 |  | Resources cannot be disassociated from a locked vault. | Contact technical support. |
| BackupService.6155 |  | Resources cannot be migrated to or from a locked vault. | Contact technical support. |
| BackupService.6156 |  | An agent cannot be removed because the file backup vault is locked. | Contact technical support. |
| BackupService.6157 |  | Migration is not allowed between common vaults and edge vaults. | Contact technical support. |
| BackupService.6218 |  | The backup is not supported in the AZ where the resource resides. | Change to another AZ or contact technical support. |
| BackupService.6219 |  | Automatic backup has been suspended for the resource. | Manually enable the automatic backup for the resource. If the problem persists, contact technical support. |
| BackupService.6230 |  | The backup is being restored. | Perform the operation after the restoration is complete. |
| BackupService.6231 |  | The backup is being deleted. | Perform the operation after the backup is deleted. |
| BackupService.6232 |  | The backup is being replicated. | Perform the operation after the replication is complete. |
| BackupService.7010 |  | Encrypted disks in edge AZs cannot be backed up. | Switch to the disk in another AZ and try again. If the problem persists, contact technical support. |
| BackupService.7118 |  | The resource and edge vault are in different AZs. | Ensure that the resource and the vault are in the same AZ. |
| BackupService.7403 |  | Invalid agent ID. | APIs used for registering and deregistering an Agent are called automatically. If any issue occurred, contact technical support. |
| BackupService.7404 |  | The target agent is performing a backup. | Try again after the target agent backup is complete. |
| BackupService.7405 |  | Abnormal Agent status. | Ensure that the agent is running properly and the network connections are normal. |
| BackupService.7406 |  | Backup path not found. | Check the backup path. If the problem persists, contact technical support. |
| BackupService.7407 |  | Max. backup paths added to the agent. | Select fewer backup paths. If the problem persists, contact technical support. |
| BackupService.7408 |  | File path to be backed up not found on the agent. | Set the file backup path on the agent and try again. |
| BackupService.7409 |  | Invalid file backup. | Use the correct file path backup ID for restoration. |
| BackupService.7411 |  | Backup cannot continue once the pay-per-use vault reaches its capacity. | Change the payment method for the vault and try again. |
| BackupService.7412 |  | This setting cannot be turned off when the vault's used space already exceeds the vault capacity. | Increase the vault capacity or contact technical support. |
| BackupService.7413 |  | The current account does not support Continue Backup If Vault Is Full. | Contact technical support. |
| BackupService.7416 |  | This operation is not allowed for a non-management account or a delegated account. | Check the permissions of the account. |
| BackupService.7417 |  | The organizational policy must be in the Available state. | Check the organizational policy status or ensure that the operation meets requirements. |
| BackupService.7420 |  | Dedicated vaults cannot be created. | Contact technical support. |
| BackupService.7421 |  | The size of the dedicated vault exceeds the remaining capacity of the dedicated cluster. | Check the remaining capacity or increase the capacity and try again. |
| BackupService.7422 |  | Multi-AZ dedicated vaults cannot be created. | Change the settings. If the problem persists, contact technical support. |
| BackupService.7423 |  | Dedicated vaults do not support scale-in. | Contact technical support. |
| BackupService.7425 |  | Failed to obtain the dedicated cluster information. | Check the network connections and try again later. If the problem persists, contact technical support. |
| BackupService.7428 |  | This operation is only allowed for the organizational policy creator. | Check the account ID in the request. |
| BackupService.7433 |  | Vaults are being migrated and cannot be deleted. | Check the vault status, and try again after the migration is complete. |
| BackupService.7438 |  | Cross-account replication failed. | Correct the error based on the information provided. If the problem persists, contact technical support. |
| BackupService.7442 |  | Application-consistent backup not supported. | Contact technical support. |
| BackupService.7446 |  | The applicable scope of an organizational policy cannot be modified. | Contact technical support. |
| BackupService.7451 |  | Intra-region cross-account replication not supported. | Use cross-account replication across different regions. If the problem persists, contact technical support. |
| BackupService.7452 |  | Cross-account, same-region replication cannot be performed between different users under the same account. | Use cross-account, same-region replication. If the issue persists, contact technical support. |
| BackupService.7453 |  | Insufficient CloudPond quota. | Apply for a higher quota and try again. |
| BackupService.7454 |  | Encrypted backups cannot be shared. | Check the backup type. Only cloud server backups and EVS disk backups can be shared. |
| BackupService.7457 |  | Accounts that belong to different organizations cannot be used for intra-organization cross-account replication. | Place the accounts in the same organization and try again. |
| BackupService.7458 |  | The account has not been added to any organization. | Add the account to the organization and try again. |
| BackupService.7459 |  | The retention policy of a WORM vault cannot be changed from time-based to quantity-based. | Contact technical support. |
| BackupService.7460 |  | The number of retained backups in a WORM vault cannot be reduced. | Contact technical support. |
| BackupService.7461 |  | A WORM vault with a quantity-based retention policy cannot be created. | Only a time-based retention policy can be selected when you create a WORM vault. Check the retention rule of the policy. If the problem persists, contact technical support. |
| BackupService.7462 |  | A WORM vault cannot have a quantity-based retention policy applied. | Select an appropriate time-based retention policy or contact technical support. |
| BackupService.7464 |  | Vault type mismatch. | Target vault type mismatch. |
| BackupService.7469 |  | Snapshot export not supported. | Contact technical support. |
| BackupService.7470 |  | Cross-region cross-account replication not supported. | Cross-account cross-region replication not supported. |
| BackupService.7471 |  | The destination vault must retain at least as many backups as the WORM vault. | Ensure that the destination vault has at least as many backups as the source vault. |
| BackupService.7473 |  | Failed to create the snapshot metadata. | Contact technical support. |
| BackupService.7474 |  | Failed to update the snapshot metadata. | Contact technical support. |
| BackupService.7479 |  | Cross-cloud replication link abnormal. | The network status is abnormal. Try again later. If the problem persists, contact technical support. |
| BackupService.7480 |  | Failed to query the destination cloud's vault information. | Correct the error based on the information provided or contact technical support. |
| BackupService.7481 |  | Failed to query the destination cloud's project information. | Correct the error based on the information provided or contact technical support. |
| BackupService.7482 |  | The selected encrypted vault is not supported. | Select a supported encryption algorithm. |
| BackupService.7483 |  | Failed the CMK check. | Contact technical support. |
| BackupService.7485 |  | Data cannot be replicated to a vault that uses a different encryption algorithm. | Check the vault encryption type. |
| BackupService.7486 |  | Cross-cloud replication credential is unavailable. | Check the key name. |
| BackupService.7488 |  | Backup not allowed for dedicated vaults. | Check the vault type. |
| BackupService.7490 |  | The cross-cloud replication credential name must be unique. | Check the name. |
| BackupService.7491 |  | Cross-cloud replication not allowed. | Check whether the corresponding function is enabled. |
| BackupService.7492 |  | Failed to create key-grant. | Contact technical support. |
| BackupService.7493 |  | No backup is available for replication. | Check whether there is any content to replicate. |
| BackupService.7512 |  | The current SFS Turbo file system does not support backup. | Protect the qualified SFS Turbo file systems. |
| BackupService.7513 |  | The current SFS Turbo file system does not support restoration. | SFS Turbo file systems do not support restoration. Use a backup of another type to restore data. |
| BackupService.7601 |  | Desktop backups can only be restored to the original desktops. | Restore to the original desktop. |
| BackupService.7602 |  | Backup is not supported for desktop in this state. | Perform this operation when the desktop is in the correct state. Check the Workspace documentation or contact technical support. |
| BackupService.7603 |  | Restoration is not supported for desktop in this state. | Perform this operation when the desktop is in the correct state. Check the Workspace documentation or contact technical support. |
| BackupService.7604 |  | Desktop backups retained beyond the preset period cannot be used for restoration. | Select a backup from the specified date for restoration. |
| BackupService.7619 |  | Only the policy creator is allowed to perform this operation. | Ensure that the policy creator is the same as the request initiator. |
| BackupService.1015 |  | The tenant ID in the request does not match the project ID in the token. | Check the tenant ID. |
| BackupService.8601 |  | The current user is frozen. | Unfreeze the resource and try again. |
| BackupService.8602 |  | The current user is restricted. | Remove the restriction and try again. |
| BackupService.8603 |  | This resource is frozen. | Unfreeze the resource and try again. |
| BackupService.8604 |  | The disk is frozen. | Unfreeze the resource and try again. |
| BackupService.7410 |  | Agent not found. | If the Agent registration or deregistration is abnormal, contact technical support. |
| BackupService.7414 |  | Organizational policy not found. | Check the organizational policy ID and try again. |
| BackupService.7426 |  | Project ID of the destination region not found. | Check the target project ID. |
| BackupService.7466 |  | The snapshot export task with the specified ID is not found. | Check the ID and make sure the task has been created. |
| BackupService.7484 |  | Encryption data not found. | Check the CMK ID. |
| BackupService.7487 |  | Cross-cloud replication task not found. | Check the task ID. |
| BackupService.7489 |  | Cross-cloud replication credential not found. | Contact technical support. |
| BackupService.7600 |  | Desktop not found. | Desktop not found. |
| BackupService.7401 |  | Abnormal agent heartbeat. | Ensure that the agent is running properly and the network connections are normal. |
| BackupService.7437 |  | Failed to obtain account information based on the project ID. | Check the project ID. |
| BackupService.7439 |  | Query organization info failed. | Correct the error based on the information provided. If the problem persists, contact technical support. |
| BackupService.7441 |  | Replication is not allowed for the current type of backups. | Check the backup type. |
| BackupService.7443 |  | Failed to create or query the destination RDS replication vault. | Contact technical support. |
| BackupService.7467 |  | Failed to create the snapshot export task. | Failed to create the snapshot export task. Try again later. If the problem persists, contact technical support. |
| BackupService.7468 |  | Failed to delete the snapshot export agency. | Correct the error based on the information provided or contact technical support. |
| BackupService.7475 |  | Failed to create the snapshot bucket authorization. | Try again. If the problem persists, contact technical support. |
| BackupService.7476 |  | Failed to obtain the cross-cloud replication link. | Contact technical support. |
| BackupService.7477 |  | The cross-cloud replication task failed. | Contact technical support. |
| BackupService.7478 |  | Failed to obtain the encryption information of the destination vault. | Contact technical support. |
| BackupService.6221 |  | The EVS disk type is being changed. | Please try again later. |
| BackupService.6222 |  | The EVS disk attached to the cloud server is being changed. | Please try again later. |

