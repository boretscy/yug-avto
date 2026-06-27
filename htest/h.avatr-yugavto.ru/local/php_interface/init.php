<?php

	require_once __DIR__.'/YApp/YApp.php';
    $yapp = new YApp();

function showArray($aRR){
    global $USER;
    if ($USER->IsAdmin()){
        echo '<pre style="text-align: left; word-wrap: break-word; background: #fff; color: #000; display: block; width: 100%; box-sizing: border-box; padding: 10px; border-radius: 3px;">';
        print_r($aRR);
        echo '</pre>';
    }
}