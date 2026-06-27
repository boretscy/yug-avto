<div class="dealerships-on-main-view-image position-relative mb-5 w-100" style="background-image: url(<?= $view['PICTURE'];?>);">
	<div class="dealerships-on-main-view-image-logo b-radius-yaradius15 bg-yawhite b-yagray p-2 d-flex align-items-center justify-content-center position-absolute">
		<img class="w-100" src="<?= $view['BRAND'];?>" />
	</div>
	<div class="dealerships-on-main-view-image-close b-radius-yaradius8 d-flex align-items-center justify-content-center position-absolute">
		<img src="<?= SITE_TEMPLATE_PATH;?>/assets/images/svg/cross.svg" />
	</div>
</div>
<div class="dealerships-on-main-view-info px-4 w-100 mb-5">
	<div class="h3 block-title d-flex align-items-center justify-content-start"><?= $view['NAME'];?> <img class="dealerships-on-main-view-info-title-image ms-3" src="<?= SITE_TEMPLATE_PATH.'/assets/images/svg/arrow-right-yellow.svg';?>" /></div>
	<div class="row dealerships-on-main-view-info-content text-minus my-2">
		<div class="col-1 my-1 d-flex align-items-center"><img src="<?= $templateFolder.'/images/address.svg';?>" /></div>
		<div class="col-11 my-1"><?= $view['ADDRESS'];?></div>
		<div class="col-1 my-1 d-flex align-items-center"><img src="<?= $templateFolder.'/images/work.svg';?>" /></div>
		<div class="col-11 my-1"><?= $view['WORK'];?></div>
		<div class="col-1 d-flex align-items-center"><img src="<?= $templateFolder.'/images/phone.svg';?>" /></div>
		<div class="col-11"><a href="tel:<?= YApp::phoneIn($view['PHONE']);?>" class="h3 block-title c-yablack c-h-yablack text-decoration-none"><?= YApp::phoneOut($view['PHONE']);?></a></div>
		<div class="col-1 my-1 d-flex align-items-center"><img src="<?= $templateFolder.'/images/site.svg';?>" /></div>
		<div class="col-11 my-1"><a href="<?= $view['SITE']['LINK'];?>" class="c-yablack c-h-yablack text-decoration-none"><?= parse_url($view['SITE']['LINK'])['host'];?></a></div>
	</div>
</div>
<div class="dealerships-on-main-view-biuttons px-4 w-100 pb-5">
	<a href="#" class="b-radius-yaradius15 d-block py-2 text-center c-yablack c-h-yablack bg-yayellow bg-h-yadarkyellow text-decoration-none mb-3">Заказать звонок</a>
	<?php if ($view['BUTTONS']['CIS']) { ?>
	<a href="#" class="b-radius-yaradius15 d-block py-2 text-center c-yablack c-h-yablack bg-yalightgray bg-h-yayellow text-decoration-none mb-3">Автомобили в наличии</a>
	<?php } ?>
	<?php if ($view['BUTTONS']['SERVICE']) { ?>
	<a href="#" class="b-radius-yaradius15 d-block py-2 text-center c-yablack c-h-yablack bg-yalightgray bg-h-yayellow text-decoration-none mb-3">Запись на сервис</a>
	<?php } ?>
	<a href="<?= $view['BUTTONS']['MAP'];?>" target="_blank" class="b-radius-yaradius15 d-block py-2 text-center c-yablack c-h-yablack bg-yalightgray bg-h-yayellow text-decoration-none">Построить маршрут</a>
</div>