#include <linux/module.h>
#include <linux/proc_fs.h>
#include <linux/seq_file.h>

MODULE_LICENSE("GPL");
MODULE_AUTHOR("Tu Nombre");
MODULE_DESCRIPTION("Sonda de telemetria de contenedores");

// Reemplaza TUCARNET por tu número real
#define PROC_NAME "continfo_pr1_so1_TUCARNET"

static int escribir_datos(struct seq_file *m, void *v) {
    seq_printf(m, "Modulo inicializado. Datos de RAM y CPU pendientes.\n");
    return 0;
}

static int al_abrir(struct inode *inode, struct file *file) {
    return single_open(file, escribir_datos, NULL);
}

static const struct proc_ops operaciones = {
    .proc_open = al_abrir,
    .proc_read = seq_read,
    .proc_lseek = seq_lseek,
    .proc_release = single_release,
};

static int __init cargar_modulo(void) {
    proc_create(PROC_NAME, 0, NULL, &operaciones);
    printk(KERN_INFO "Módulo cargado: Archivo /proc/%s creado.\n", PROC_NAME);
    return 0;
}

static void __exit descargar_modulo(void) {
    remove_proc_entry(PROC_NAME, NULL);
    printk(KERN_INFO "Módulo descargado: Archivo /proc/%s eliminado.\n", PROC_NAME);
}

module_init(cargar_modulo);
module_exit(descargar_modulo);